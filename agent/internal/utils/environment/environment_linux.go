//go:build linux

package environment

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/jezek/xgb"
	"github.com/nougght/monitoring-system/pkg/util"
)

func check(ctx context.Context) (res *CheckUp, err error) {
	res = &CheckUp{}

	displayAvailable, displayServer, err := checkDisplay(ctx)
	if err != nil {
		return nil, err
	}
	res.DisplayServer = &displayServer
	res.GUIAvailable = &displayAvailable

	dbusNames, err := listDBusNames()
	if err == nil {
		trayAvailable := false
		notificationsAvailable := false

		for _, name := range dbusNames {
			if name == "org.freedesktop.Notifications" {
				notificationsAvailable = true
			}
			// StatusNotifierItem (используется в KDE, GNOME с расширением, XFCE и т.д.)
			if name == "org.kde.StatusNotifierWatcher" {
				trayAvailable = true
			}
		}
		res.TrayAvailable = &trayAvailable
		res.NotificationsAvailable = &notificationsAvailable
	}

	// if X display available, may work legacy XEmbed tray
	if !util.UnPtr(res.TrayAvailable) && util.UnPtr(res.DisplayServer) == DisplayServerX {
		res.TrayAvailable = &displayAvailable
	}

	return res, nil
}

func checkDisplay(ctx context.Context) (available bool, displayServer string, err error) {
	displayServer = ""
	waylandDisplay := os.Getenv("WAYLAND_DISPLAY")
	if waylandDisplay != "" {
		log.Printf("Wayland display from env: %s", waylandDisplay)
		displayServer = DisplayServerWayland
		available := checkWayland(ctx, waylandDisplay)

		if available {
			return true, displayServer, nil
		}
	}

	xDisplay := os.Getenv("DISPLAY")
	if xDisplay != "" {
		log.Printf("X display from env: %s", xDisplay)
		displayServer = DisplayServerX
		available := checkX(xDisplay)
		if available {
			return true, displayServer, nil
		}
	}

	return false, displayServer, nil
}

// checkWayland tries to connect to Wayland socket
func checkWayland(ctx context.Context, display string) bool {
	socketPath := display
	if !filepath.IsAbs(display) {
		runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
		if runtimeDir == "" {
			log.Println("XDG_RUNTIME_DIR not set")
			return false
		}
		socketPath = filepath.Join(runtimeDir, display)
	}

	conn, err := net.DialTimeout("unix", socketPath, 500*time.Millisecond)
	if err != nil {
		log.Printf("failed dial wayland socket: %v", err)
		return false
	}
	_ = conn.Close()
	return true
}

// checkX tries to connect to X server
func checkX(display string) bool {
	conn, err := xgb.NewConnDisplay(display)
	if err != nil {
		log.Printf("failed to connect to X display: %v", err)
		return false
	}
	conn.Close()
	return true
}

func listDBusNames() ([]string, error) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to session bus: %v", err)
	}
	defer func() {
		_ = conn.Close()
	}()

	var names []string
	err = conn.BusObject().Call("org.freedesktop.DBus.ListNames", 0).
		Store(&names)
	if err != nil {
		return nil, fmt.Errorf("failed to list names: %v", err)
	}

	return names, nil
}
