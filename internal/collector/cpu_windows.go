package collector

import "github.com/shirou/gopsutil/v3/process"
import "fmt"

func TopCPUProcesses(threshold float64) {
	procs, _ := process.Processes()

	for _, p := range procs {
		percent, _ := p.CPUPercent()
		if percent > threshold {
			name, _ := p.Name()
			fmt.Println(name, percent)
		}
	}
}