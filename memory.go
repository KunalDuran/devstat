package devstat

import (
	"fmt"
	"math"
	"os"

	"github.com/shirou/gopsutil/mem"
	"github.com/shirou/gopsutil/process"
)

func MemoryStats() (*MemoryInfo, error) {
	memory, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}

	return &MemoryInfo{
		TotalGB:  float32(math.Round(float64(memory.Total)/1024/1024/1024*100) / 100),
		UsedGB:   float32(math.Round(float64(memory.Used)/1024/1024/1024*100) / 100),
		CachedGB: float32(math.Round(float64(memory.Cached)/1024/1024/1024*100) / 100),
	}, nil
}

func MemoryByPid(pid int32) {
	// Get the current process ID
	if pid == 0 {
		pid = int32(os.Getpid())
	}

	// Create a new process instance
	p, err := process.NewProcess(pid)
	if err != nil {
		panic(err)
	}

	// Get memory info
	memInfo, err := p.MemoryInfo()
	if err != nil {
		panic(err)
	}

	// RSS is Resident Set Size, the non-swapped physical memory a process has used.
	fmt.Printf("Memory Info:\n")
	fmt.Printf("RSS: %v bytes\n", memInfo.RSS)
	fmt.Printf("VMS: %v bytes\n", memInfo.VMS) // Virtual Memory Size
}
