//go:build linux

package winapi

import (
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

var (
	notifyMu sync.Mutex
	notifyID uint32
)

func ShowToast(kind ToastKind, title, sub, corner string, mon Monitor) {
	sendNotification(title, sub, -1)
}

func ShowToastProgress(title, sub string, progress float64, corner string, mon Monitor) {
	pct := int(progress * 100)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	sendNotification(title, sub, pct)
}

func sendNotification(title, body string, progress int) {
	go func() {
		conn, err := dbus.SessionBus()
		if err != nil {
			return
		}
		notifyMu.Lock()
		replaces := notifyID
		notifyMu.Unlock()

		hints := map[string]dbus.Variant{
			"transient": dbus.MakeVariant(true),
		}
		if progress >= 0 {
			hints["value"] = dbus.MakeVariant(int32(progress))
		}
		obj := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")
		call := obj.Call("org.freedesktop.Notifications.Notify", 0,
			"Snag",
			replaces,
			"snag",
			title,
			body,
			[]string{},
			hints,
			int32((4 * time.Second).Milliseconds()),
		)
		if call.Err == nil && len(call.Body) > 0 {
			if id, ok := call.Body[0].(uint32); ok {
				notifyMu.Lock()
				notifyID = id
				notifyMu.Unlock()
			}
		}
	}()
}
