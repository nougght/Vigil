//go:build windows

package environment

import (
	"context"
	"log"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                       = windows.NewLazySystemDLL("user32.dll")
	procGetProcessWindowStation  = user32.NewProc("GetProcessWindowStation")
	procGetUserObjectInformation = user32.NewProc("GetUserObjectInformationW")
	procFindWindowW              = user32.NewProc("FindWindowW")
)

const uoiName = 2 // UOI_NAME

func check(ctx context.Context) (res *CheckUp, err error) {
	res = &CheckUp{}
	guiAvailable := false
	trayAvailable := false

	defer func() {
		res.GUIAvailable = &guiAvailable
		res.TrayAvailable = &trayAvailable
		// explorer handles both tray and notifications
		res.NotificationsAvailable = &trayAvailable
	}()

	if !isInteractiveSession() {
		log.Printf("windows session is not interactive session")
		return res, nil
	}

	guiAvailable = true
	if !isExplorerRunning() {
		log.Printf("windows explorer window not available")
		return res, nil
	}
	trayAvailable = true

	return res, nil
}

// isInteractiveSession checks is current session is interactive (WinSta0)
func isInteractiveSession() bool {
	hwinsta, _, _ := procGetProcessWindowStation.Call()
	if hwinsta == 0 {
		return false
	}

	var needed uint32
	// get buffer size
	_, _, _ = procGetUserObjectInformation.Call(hwinsta, uoiName, 0, 0, uintptr(unsafe.Pointer(&needed)))
	if needed == 0 {
		return false
	}

	buf := make([]uint16, needed/2)
	ret, _, _ := procGetUserObjectInformation.Call(
		hwinsta,
		uoiName,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(needed),
		uintptr(unsafe.Pointer(&needed)),
	)
	if ret == 0 {
		return false
	}

	name := windows.UTF16ToString(buf)
	// "WinSta0" - only interactive window station
	// services work in "Service-0x0-..."
	return strings.EqualFold(name, "WinSta0")
}

// isExplorerRunning checks availability of explorer window (handles tray)
func isExplorerRunning() bool {
	className, err := windows.UTF16PtrFromString("Shell_TrayWnd")
	if err != nil {
		return false
	}

	hwnd, _, _ := procFindWindowW.Call(
		uintptr(unsafe.Pointer(className)),
		0, // lpWindowName = nil (search only by className)
	)

	return hwnd != 0
}
