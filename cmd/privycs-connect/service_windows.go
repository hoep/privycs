//go:build windows

package main

import (
	"fmt"
)

func serviceInstall(log *Logger) error {
	return fmt.Errorf("systemd service management is not available on Windows. Use Windows Services (sc.exe) or Task Scheduler instead")
}

func serviceUninstall(log *Logger) error {
	return fmt.Errorf("systemd service management is not available on Windows")
}

func serviceEnable(log *Logger) error {
	return fmt.Errorf("systemd service management is not available on Windows")
}

func serviceDisable(log *Logger) error {
	return fmt.Errorf("systemd service management is not available on Windows")
}

func serviceStart(log *Logger) error {
	return fmt.Errorf("systemd service management is not available on Windows")
}

func serviceStop(log *Logger) error {
	return fmt.Errorf("systemd service management is not available on Windows")
}

func serviceStatus(log *Logger) {
	fmt.Println("Service management is not available on Windows.")
	fmt.Println("Use Windows Services (services.msc) or Task Scheduler instead.")
}

func ensureResolvconf(log *Logger) {
	// Not needed on Windows
}
