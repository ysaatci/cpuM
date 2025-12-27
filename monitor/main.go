package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/ysaatci/cpuM/internal/analyzer"
	"github.com/ysaatci/cpuM/internal/collector"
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

		analyzer.DetectSpikes(usages)

		collector.TopCPUProcesses(5)
	}
}

