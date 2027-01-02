package main

import (
	"context"
	"time"
)

const (
	channelStatusDescription = "Состояние выбранного канала из памяти GoProxy. detail=compact сокращает статус исправного канала с известной базой. wait_timeout_ms до 30000 ожидает возможности отправки. Проверяйте can_dispatch и wait_result. Не обращается к 1С."
	channelListDescription   = "Доступные каналы GoProxy по базам. detail=compact сокращает список при известных базах и исправных каналах. Не переключает маршрут и не запускает команды 1С."
)

func discoveryInput(name string) object {
	props := object{}
	if name == "get_channel_status" || name == "list_channels" {
		props["detail"] = object{"type": "string", "enum": []string{"full", "compact"}, "default": "full"}
		if name == "get_channel_status" {
			props["wait_timeout_ms"] = statusWaitSchema()
		}
	}
	return object{"type": "object", "properties": props, "additionalProperties": false}
}

func discoveryOptions(name string, args object) (compact bool, wait time.Duration, ok bool) {
	for key, value := range args {
		switch {
		case key == "detail" && (name == "get_channel_status" || name == "list_channels"):
			if value != "full" && value != "compact" {
				return false, 0, false
			}
			compact = value == "compact"
		case key == "wait_timeout_ms" && name == "get_channel_status":
			wait, ok = statusWait(args)
			if !ok {
				return false, 0, false
			}
		default:
			return false, 0, false
		}
	}
	return compact, wait, true
}

func freshContact(value any) bool {
	contact, _ := value.(object)
	return contact["state"] == "fresh"
}

func dispatchSignal(row object) string {
	if row["can_dispatch"] == true {
		// The compact projection already checked the full readiness fields.
		if row["detail"] == "compact" {
			return "ready"
		}
		if row["transport"] == "rdp_dvc" {
			if row["link"] == "online" && freshContact(row["transport_contact"]) {
				return "ready"
			}
		} else if freshContact(row["form_contact"]) &&
			(row["transport"] != "file" || row["admission"] == "open" && !busyFileForm(row)) {
			return "ready"
		}
	}
	switch row["dispatch_reason"] {
	case "reconciliation_required", "storage_unavailable", "protocol_error", "access_denied", "stale_generation":
		return "blocked"
	default:
		return ""
	}
}

func busyFileForm(row object) bool {
	if row["transport"] != "file" {
		return false
	}
	forms, _ := row["instances"].([]object)
	for _, form := range forms {
		if form["fresh"] != true {
			continue
		}
		switch form["state"] {
		case "idle", "waiting_executor":
		default:
			return true
		}
	}
	return false
}

func compactChannel(row object) bool {
	forms, _ := row["instances"].([]object)
	warnings, _ := row["warnings"].([]string)
	if row["database_id"] == nil || row["database_id"] == "" || row["session_count"] != 1 ||
		len(forms) != 1 || forms[0]["fresh"] != true || len(warnings) != 0 ||
		row["operation_id"] != nil || row["reconciliation_operation_id"] != nil ||
		row["dispatch_reason"] != "" || !freshContact(row["transport_contact"]) || !freshContact(row["form_contact"]) ||
		dispatchSignal(row) != "ready" {
		return false
	}
	if row["transport"] == "rdp_dvc" {
		return forms[0]["version_known"] == true
	}
	if row["queued_count"] != 0 || row["awaiting_result_count"] != 0 || forms[0]["compatibility"] != "compatible" {
		return false
	}
	if row["transport"] == "file" {
		recovery, _ := row["recovery"].(object)
		return row["admission"] == "open" && recovery["next_action"] == "none"
	}
	return true
}

func projectedChannel(row object, compact bool) object {
	if !compact || !compactChannel(row) {
		return row
	}
	short := object{"detail": "compact"}
	for _, field := range []string{"success", "version", "proxy_version", "channel", "transport", "link",
		"database_id", "can_dispatch", "session_count", "form_contact", "transport_contact", "wait_result"} {
		if value, ok := row[field]; ok {
			short[field] = value
		}
	}
	return short
}

func compactDirectory(out object) {
	out["detail"] = "compact"
	for _, group := range out["groups"].([]object) {
		for _, row := range group["channels"].([]object) {
			row["presence"] = object{"state": "fresh"}
			delete(row, "dynamic")
			delete(row, "warnings")
		}
	}
}

func (l *lane) discoveryStatus(ctx context.Context, stamp routeStamp, compact bool, wait time.Duration) (object, error) {
	return waitForStatus(ctx, wait, l.newStatusWaitGuard(ctx, stamp, true), func(context.Context) (object, error) {
		if !lockStatusSnapshot(&l.mutex, wait) {
			return nil, nil
		}
		defer l.mutex.Unlock()
		if l.host != nil || l.hostReleased || l.retired || l.parked {
			return failure("tool_unavailable"), nil
		}
		row := l.channelStatusLocked()
		if compact && stamp == l.registration.route && (wait > 0 || stamp.current()) {
			if short := projectedChannel(row, true); short["detail"] == "compact" {
				return short, nil
			}
		}
		l.enrichFormsLocked(row["instances"].([]object), time.Now(), false)
		return row, nil
	}, dispatchSignal)
}

func (r *dvcRoute) discoveryStatusLocked() object {
	row := r.statusLocked()
	forms := []object{}
	if s := r.active; s != nil {
		f := object{"fresh": freshContact(row["form_contact"]), "version_known": s.monitorFields["epf_version"] != nil}
		for k, v := range s.monitorFields {
			f[k] = v
		}
		registrationTime(f, s.registered, time.Now())
		forms = append(forms, f)
	}
	row["instances"] = forms
	row["session_count"] = len(forms)
	row["last_transport"] = row["transport"]
	row["current_transport"] = nil
	if r.active != nil {
		row["current_transport"] = row["transport"]
	}
	row["database_id"] = r.db
	return row
}

func (r *dvcRoute) canCompactStatusLocked() bool {
	s := r.active
	return r.compactStatusAllowedLocked() && (s.lease == nil || s.lease.current())
}

func (r *dvcRoute) compactStatusAllowedLocked() bool {
	return !r.revoked.Load() && !r.resetting && r.reviewID == "" && r.active != nil
}

func (r *dvcRoute) discoveryStatus(ctx context.Context, generation string, compact bool, wait time.Duration) object {
	out, _ := waitForStatus(ctx, wait, r.newStatusWaitGuard(generation), func(context.Context) (object, error) {
		if !lockStatusSnapshot(&r.mu, wait) {
			return nil, nil
		}
		defer r.mu.Unlock()
		row := r.discoveryStatusLocked()
		eligible := compact && generation == r.active.generation() && r.compactStatusAllowedLocked()
		if eligible && wait == 0 {
			eligible = r.canCompactStatusLocked()
		}
		return projectedChannel(row, eligible), nil
	}, dispatchSignal)
	return out
}
