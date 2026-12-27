package environment

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/nougght/monitoring-system/pkg/util"
	"github.com/shirou/gopsutil/v4/host"
)

type CheckUp struct {
	GUIAvailable           *bool
	OSType                 string
	OSArch                 string
	DisplayServer          *string
	TrayAvailable          *bool
	NotificationsAvailable *bool
}

func (c *CheckUp) Print() {
	fmt.Println(strings.Repeat("#", 20))
	fmt.Println("Environment info:")
	fmt.Printf("OS: %s\n", c.OSType)
	fmt.Printf("Arch: %s\n", c.OSArch)
	fmt.Printf("Display available: %v\n", util.UnPtr(c.GUIAvailable))
	if c.OSType == OSTypeLinux {
		fmt.Printf("Display server(linux): %s\n", util.UnPtr(c.DisplayServer))
	}
	fmt.Printf("Tray available: %v\n", util.UnPtr(c.TrayAvailable))
	fmt.Printf("Notifications available: %v\n", util.UnPtr(c.NotificationsAvailable))
	fmt.Println(strings.Repeat("#", 20))
}

const (
	DisplayServerX       = "x"
	DisplayServerWayland = "wayland"
)

const (
	OSTypeWindows = "windows"
	OSTypeLinux   = "linux"
)

func Check(ctx context.Context) (*CheckUp, error) {
	hostInfo, err := host.InfoWithContext(ctx)
	if err != nil {
		log.Printf("failed to get host info: %v", err)
	}

	osType := hostInfo.OS
	osArch := hostInfo.KernelArch

	if osType != OSTypeWindows && osType != OSTypeLinux {
		return &CheckUp{
			OSType: osType,
			OSArch: osArch,
		}, nil
	}

	result, err := check(ctx)
	if err != nil {
		log.Printf("failed to check environment: %v", err)
	}

	result.OSType = osType
	result.OSArch = osArch
	return result, nil
}
