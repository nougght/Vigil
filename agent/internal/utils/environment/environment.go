package environment

import (
	"context"
	"log"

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
