package main

import (
	"context"
	"testing"
	"time"
	"unsafe"
)

func TestProxyTrayNativeLayout(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) == 8 {
		if unsafe.Sizeof(proxyTrayClass{}) != 72 || unsafe.Sizeof(proxyTrayMessage{}) != 48 || unsafe.Sizeof(proxyTrayIconData{}) != 976 {
			t.Fatal("proxy tray structures do not match the Win32 64-bit ABI")
		}
	}
}

func TestProxyTrayEarlyShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	stopped := make(chan struct{})
	exitRequested := make(chan struct{}, 1)
	stop := startProxyTray(ctx, 6004, "", func() { exitRequested <- struct{}{} })
	go func() {
		defer close(stopped)
		stop()
	}()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("proxy tray blocked shutdown when its context was already cancelled")
	}
	select {
	case <-exitRequested:
		t.Fatal("cancelling the tray must not initiate proxy shutdown")
	default:
	}
}
