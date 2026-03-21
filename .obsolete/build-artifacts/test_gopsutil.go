package main

import (
	"fmt"
	"github.com/shirou/gopsutil/v3/mem"
)

func main() {
	memInfo, err := mem.VirtualMemory()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("UsedPercent: %f\n", memInfo.UsedPercent)
	fmt.Printf("Total: %d bytes\n", memInfo.Total)
	fmt.Printf("Used: %d bytes\n", memInfo.Used)
	fmt.Printf("Available: %d bytes\n", memInfo.Available)
	fmt.Printf("Free: %d bytes\n", memInfo.Free)

	// Manual calculation
	if memInfo.Total > 0 {
		manualPercent := (float64(memInfo.Used) / float64(memInfo.Total)) * 100.0
		fmt.Printf("\nManual calculation: (Used / Total) * 100 = %f%%\n", manualPercent)
	}
}
