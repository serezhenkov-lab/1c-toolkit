package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	proxyTrayEvent = 0x8001 // WM_APP+1
	proxyTrayStop  = 0x8002 // WM_APP+2

	proxyIconAdd        = 0
	proxyIconModify     = 1
	proxyIconDelete     = 2
	proxyIconSetFocus   = 3
	proxyIconSetVersion = 4
)

// These structures match WNDCLASSW, MSG and NOTIFYICONDATAW.
type proxyTrayClass struct {
	style                              uint32
	proc                               uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
}

type proxyTrayPoint struct{ x, y int32 }

type proxyTrayMessage struct {
	window  uintptr
	id      uint32
	w, l    uintptr
	time    uint32
	where   proxyTrayPoint
	private uint32
}

type proxyTrayIconData struct {
	size                uint32
	window              uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, stateMask    uint32
	info                [256]uint16
	version             uint32
	title               [64]uint16
	infoFlags           uint32
	guid                windows.GUID
	balloonIcon         uintptr
}

type proxyTray struct {
	ctx                    context.Context
	shutdown               context.CancelFunc
	port                   int
	monitorReason          string
	window, taskbarCreated uintptr
	icon                   proxyTrayIconData
	stopping, menuActive   bool
}

var (
	proxyTrayUser32           = windows.NewLazySystemDLL("user32.dll")
	proxyTrayShell32          = windows.NewLazySystemDLL("shell32.dll")
	proxyTrayShellExecute     = proxyTrayShell32.NewProc("ShellExecuteW")
	proxyTrayNotify           = proxyTrayShell32.NewProc("Shell_NotifyIconW")
	proxyTrayCreateIcon       = proxyTrayUser32.NewProc("CreateIconFromResourceEx")
	proxyTrayDestroyIcon      = proxyTrayUser32.NewProc("DestroyIcon")
	proxyTrayRegisterClass    = proxyTrayUser32.NewProc("RegisterClassW")
	proxyTrayUnregisterClass  = proxyTrayUser32.NewProc("UnregisterClassW")
	proxyTrayCreateWindow     = proxyTrayUser32.NewProc("CreateWindowExW")
	proxyTrayDestroyWindow    = proxyTrayUser32.NewProc("DestroyWindow")
	proxyTrayDefWindow        = proxyTrayUser32.NewProc("DefWindowProcW")
	proxyTrayRegisterMessage  = proxyTrayUser32.NewProc("RegisterWindowMessageW")
	proxyTrayGetMessage       = proxyTrayUser32.NewProc("GetMessageW")
	proxyTrayPostMessage      = proxyTrayUser32.NewProc("PostMessageW")
	proxyTrayTranslateMessage = proxyTrayUser32.NewProc("TranslateMessage")
	proxyTrayDispatchMessage  = proxyTrayUser32.NewProc("DispatchMessageW")
	proxyTrayCreateMenu       = proxyTrayUser32.NewProc("CreatePopupMenu")
	proxyTrayAppendMenu       = proxyTrayUser32.NewProc("AppendMenuW")
	proxyTrayTrackMenu        = proxyTrayUser32.NewProc("TrackPopupMenu")
	proxyTrayDestroyMenu      = proxyTrayUser32.NewProc("DestroyMenu")
	proxyTrayEndMenu          = proxyTrayUser32.NewProc("EndMenu")
	proxyTrayGetWindow        = proxyTrayUser32.NewProc("GetWindow")
	proxyTrayGetDlgItem       = proxyTrayUser32.NewProc("GetDlgItem")
	proxyTrayForeground       = proxyTrayUser32.NewProc("SetForegroundWindow")
	proxyTrayWindowProc       = windows.NewCallback(dispatchProxyTray)
	activeProxyTray           atomic.Pointer[proxyTray]
)

func startProxyTray(ctx context.Context, port int, monitorReason string, shutdown context.CancelFunc) func() {
	ctx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		tray := proxyTray{ctx: ctx, port: port, monitorReason: monitorReason, shutdown: shutdown}
		if err := tray.run(); err != nil {
			log.Printf("GoProxy tray unavailable: %v", err)
		}
	}()
	return func() {
		stop()
		<-done
	}
}

func (t *proxyTray) run() error {
	if t.ctx.Err() != nil {
		return nil
	}
	var session uint32
	if err := windows.ProcessIdToSessionId(uint32(os.Getpid()), &session); err != nil || session == 0 {
		return err // No notification area in session 0.
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var instance windows.Handle
	if err := windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &instance); err != nil {
		return err
	}
	icon, err := newProxyTrayIcon()
	if err != nil {
		return err
	}
	defer proxyTrayDestroyIcon.Call(icon)

	class := proxyTrayClass{
		proc: proxyTrayWindowProc, instance: uintptr(instance), icon: icon,
		name: windows.StringToUTF16Ptr("ToolkitGoProxyTray"),
	}
	if atom, _, err := proxyTrayRegisterClass.Call(uintptr(unsafe.Pointer(&class))); atom == 0 {
		return os.NewSyscallError("RegisterClassW", err)
	}
	defer func() {
		proxyTrayUnregisterClass.Call(uintptr(unsafe.Pointer(class.name)), class.instance)
	}()
	title := fmt.Sprintf("GoProxy — порт %d", t.port)
	// A hidden top-level window receives the TaskbarCreated broadcast.
	t.window, _, err = proxyTrayCreateWindow.Call(0, uintptr(unsafe.Pointer(class.name)), uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(title))),
		0x80000000, 0, 0, 0, 0, 0, 0, class.instance, 0) // WS_POPUP
	if t.window == 0 {
		return os.NewSyscallError("CreateWindowExW", err)
	}
	defer proxyTrayDestroyWindow.Call(t.window)
	t.taskbarCreated, _, err = proxyTrayRegisterMessage.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("TaskbarCreated"))))
	if t.taskbarCreated == 0 {
		return os.NewSyscallError("RegisterWindowMessageW", err)
	}
	t.icon = proxyTrayIconData{
		size: uint32(unsafe.Sizeof(t.icon)), window: t.window, id: 1, icon: icon,
		flags: 1 | 2 | 4 | 0x80, callback: proxyTrayEvent, version: 4, // NIF_MESSAGE|NIF_ICON|NIF_TIP|NIF_SHOWTIP
	}
	copy(t.icon.tip[:], windows.StringToUTF16(title))
	activeProxyTray.Store(t)
	defer activeProxyTray.Store(nil)
	t.restoreIcon()
	defer t.notify(proxyIconDelete)

	wakeDone := make(chan struct{})
	stopWake := context.AfterFunc(t.ctx, func() {
		defer close(wakeDone)
		proxyTrayPostMessage.Call(t.window, proxyTrayStop, 0, 0)
	})
	defer func() {
		if !stopWake() {
			<-wakeDone
		}
	}()
	for !t.stopping {
		var m proxyTrayMessage
		n, _, err := proxyTrayGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(n) == -1 {
			return os.NewSyscallError("GetMessageW", err)
		}
		if n == 0 {
			break
		}
		proxyTrayTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		proxyTrayDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

func (t *proxyTray) notify(action uintptr) bool {
	ok, _, _ := proxyTrayNotify.Call(action, uintptr(unsafe.Pointer(&t.icon)))
	return ok != 0
}

func (t *proxyTray) restoreIcon() {
	// TaskbarCreated is also sent on DPI changes. Keep the existing identity.
	if !t.notify(proxyIconModify) && t.notify(proxyIconAdd) && !t.notify(proxyIconSetVersion) {
		t.notify(proxyIconDelete)
	}
}

func dispatchProxyTray(hwnd, msg, w, l uintptr) uintptr {
	t := activeProxyTray.Load()
	if t != nil && t.window == hwnd {
		switch msg {
		case 0x0010: // WM_CLOSE on the hidden owner is not an exit command.
			return 0
		case proxyTrayStop:
			t.stopping = true
			proxyTrayEndMenu.Call()
			popup, _, _ := proxyTrayGetWindow.Call(hwnd, 6) // GW_ENABLEDPOPUP
			if popup != 0 && popup != hwnd {
				// MB_YESNO ignores WM_CLOSE. Dismiss the owned dialog via its safe button.
				button, _, _ := proxyTrayGetDlgItem.Call(popup, 7) // IDNO
				if button != 0 {
					proxyTrayPostMessage.Call(popup, 0x0111, 7, button) // WM_COMMAND
				} else {
					proxyTrayPostMessage.Call(popup, 0x0010, 0, 0) // WM_CLOSE
				}
			}
			return 0
		case t.taskbarCreated:
			if t.ctx.Err() == nil {
				t.restoreIcon()
			}
			return 0
		case proxyTrayEvent:
			switch l & 0xffff {
			case 0x007b, 0x0400, 0x0401: // WM_CONTEXTMENU, NIN_SELECT, NIN_KEYSELECT
				t.menu(int16(w), int16(w>>16))
			}
			return 0
		}
	}
	result, _, _ := proxyTrayDefWindow.Call(hwnd, msg, w, l)
	return result
}

func (t *proxyTray) menu(x, y int16) {
	if t.menuActive || t.ctx.Err() != nil {
		return
	}
	t.menuActive = true
	defer func() {
		t.menuActive = false
		if t.ctx.Err() == nil {
			t.notify(proxyIconSetFocus)
		}
	}()
	const openMonitor, exit = 1, 2
	menu, _, _ := proxyTrayCreateMenu.Call()
	if menu == 0 {
		return
	}
	defer proxyTrayDestroyMenu.Call(menu)
	label, flags := "Открыть веб-интерфейс", uintptr(0)
	if t.monitorReason != "" {
		label += " (" + t.monitorReason + ")"
		flags = 0x0001 // MF_GRAYED
	}
	added, _, _ := proxyTrayAppendMenu.Call(menu, flags, openMonitor, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(label))))
	if added == 0 {
		return
	}
	added, _, _ = proxyTrayAppendMenu.Call(menu, 0, exit, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Выход"))))
	if added == 0 {
		return
	}
	proxyTrayForeground.Call(t.window)
	command, _, _ := proxyTrayTrackMenu.Call(menu, 0x0100|0x0080|2, uintptr(x), uintptr(y), 0, t.window, 0)
	proxyTrayPostMessage.Call(t.window, 0, 0, 0) // WM_NULL, let Explorer dismiss the menu.
	if t.ctx.Err() != nil {
		return
	}
	switch command {
	case openMonitor:
		if t.monitorReason == "" {
			t.openMonitor()
		}
	case exit:
		prompt := fmt.Sprintf("Остановить GoProxy на порту %d? Активные соединения будут разорваны.", t.port)
		answer, _ := t.messageBox(prompt, windows.MB_YESNO|windows.MB_ICONWARNING|windows.MB_DEFBUTTON2)
		if answer == 6 && t.ctx.Err() == nil { // IDYES
			t.shutdown()
		}
	}
}

func (t *proxyTray) openMonitor() {
	url := fmt.Sprintf("http://127.0.0.1:%d/ui/", t.port)
	err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE)
	if err == nil || err == syscall.Errno(windows.S_FALSE) {
		defer windows.CoUninitialize()
	}
	result, _, _ := proxyTrayShellExecute.Call(t.window, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("open"))),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(url))), 0, 0, windows.SW_SHOWNORMAL)
	if result <= 32 && t.ctx.Err() == nil {
		t.messageBox("Не удалось открыть веб-интерфейс в браузере по умолчанию.\n"+url, windows.MB_ICONERROR)
	}
}

func (t *proxyTray) messageBox(text string, flags uint32) (int32, error) {
	return windows.MessageBox(windows.HWND(t.window), windows.StringToUTF16Ptr(text), windows.StringToUTF16Ptr("GoProxy"), flags)
}

// Two server slots on a teal background distinguish the proxy from the RDP agent.
func newProxyTrayIcon() (uintptr, error) {
	const size, header = 32, 40
	const mask = header + size*size*4
	bits := make([]byte, mask+size*4)
	binary.LittleEndian.PutUint32(bits, header)
	binary.LittleEndian.PutUint32(bits[4:], size)
	binary.LittleEndian.PutUint32(bits[8:], size*2) // Color bitmap and AND mask.
	binary.LittleEndian.PutUint16(bits[12:], 1)     // Planes.
	binary.LittleEndian.PutUint16(bits[14:], 32)
	for y := range size {
		row := size - 1 - y
		for x := range size {
			dx, dy := max(0, 6-x, x-25), max(0, 6-y, y-25)
			if dx*dx+dy*dy > 36 {
				bits[mask+row*4+x/8] |= 0x80 >> (x % 8)
				continue
			}
			color := uint32(0xff08786e)
			if x >= 6 && x < 26 && (y >= 7 && y < 14 || y >= 18 && y < 25) {
				color = 0xffe6fffa
				if x >= 8 && x < 12 {
					color = 0xff08786e
				}
			}
			binary.LittleEndian.PutUint32(bits[header+(row*size+x)*4:], color)
		}
	}
	icon, _, err := proxyTrayCreateIcon.Call(uintptr(unsafe.Pointer(&bits[0])), uintptr(len(bits)),
		1, 0x00030000, size, size, 0) // TRUE, RT_ICON resource version, unshared.
	if icon == 0 {
		return 0, os.NewSyscallError("CreateIconFromResourceEx", err)
	}
	return icon, nil
}
