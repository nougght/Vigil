package main

import (
	"agent/internal/utils/environment"
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"github.com/nougght/monitoring-system/pkg/util"
)

func main() {
	rootCtx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	envCheckResult, err := environment.Check(rootCtx)
	if err != nil {
		log.Fatalf("Error checking environment: %v", err)
	}

	fmt.Println("Environment info:")
	fmt.Printf("OS: %s\n", envCheckResult.OSType)
	fmt.Printf("Arch: %s\n", envCheckResult.OSArch)
	fmt.Printf("Display available: %v\n", util.UnPtr(envCheckResult.GUIAvailable))
	if envCheckResult.OSType == environment.OSTypeLinux {
		fmt.Printf("Display server(linux): %s\n", util.UnPtr(envCheckResult.DisplayServer))
	}
	fmt.Printf("Tray available: %v\n", util.UnPtr(envCheckResult.TrayAvailable))
	fmt.Printf("Notifications available: %v\n", util.UnPtr(envCheckResult.NotificationsAvailable))
}
