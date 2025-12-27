
package analyzer

import "fmt"

const threshold = 85.0
func DetectSpikes(usages []float64)  {
	for core, u := range usages {
		if u >= threshold {
			fmt.Printf("CPU spike on core %d: %.1f%%\n", core, u)
		}
	}
}