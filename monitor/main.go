package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
)


func main() {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		usages, err := cpu.Percent(0, true)

		if err != nil {
			panic(err)
		}

		for i,u := range usages {
			fmt.Printf("Core %d: %.1f%%\n", i, u)
		}
		fmt.Printf("==========")

		detectSpikes(usages)
	}
}

const threshold = 85.0
func detectSpikes(usages []float64)  {
	for core, u := range usages {
		if u >= threshold {
			fmt.Printf("CPU spike on core %d: %.1f%%\n", core, u)
		}
	}
}