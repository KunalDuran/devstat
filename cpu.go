package devstat

import (
	"math"
	"time"

	"github.com/shirou/gopsutil/cpu"
)

func cpuUsage() (*CPUInfo, error) {
	cpuRates, err := cpu.Percent(time.Second, true)
	if err != nil {
		return nil, err
	}
	// calculate average cpu usage
	var totalCpuUsage float64
	for _, rate := range cpuRates {
		totalCpuUsage += rate
	}
	// round to ceil
	cpuUsage := uint8(math.Round(totalCpuUsage / float64(len(cpuRates))))
	physicalCores, _ := cpu.Counts(false)
	logicalCores, _ := cpu.Counts(true)

	infoStat, err := cpu.Info()
	if err != nil {
		return nil, err
	}

	return &CPUInfo{
		TotalUsage:    cpuUsage,
		PhysicalCores: physicalCores,
		LogicalCores:  logicalCores,
		Model:         infoStat[0].ModelName,
		Frequency:     infoStat[0].Mhz,
	}, nil
}
