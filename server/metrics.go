package server

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func cpuUsagePercent(prevTotal *uint64, prevIdle *uint64, prevOK *bool) float64 {
	total, idle, ok := readProcStatCPU()
	if !ok {
		return 0
	}
	if !*prevOK {
		*prevTotal = total
		*prevIdle = idle
		*prevOK = true
		return 0
	}
	dTotal := float64(total - *prevTotal)
	dIdle := float64(idle - *prevIdle)
	*prevTotal = total
	*prevIdle = idle
	if dTotal <= 0 {
		return 0
	}
	used := (dTotal - dIdle) / dTotal * 100
	if used < 0 {
		return 0
	}
	if used > 100 {
		return 100
	}
	return used
}

func readProcStatCPU() (uint64, uint64, bool) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return 0, 0, false
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	if !scanner.Scan() {
		return 0, 0, false
	}
	line := scanner.Text()
	if !strings.HasPrefix(line, "cpu ") {
		return 0, 0, false
	}
	parts := strings.Fields(line)
	if len(parts) < 5 {
		return 0, 0, false
	}
	var total uint64
	var idle uint64
	for i := 1; i < len(parts); i++ {
		v, err := strconv.ParseUint(parts[i], 10, 64)
		if err != nil {
			return 0, 0, false
		}
		total += v
		if i == 4 {
			idle = v
		}
	}
	return total, idle, true
}

func memUsagePercent() float64 {
	memTotal, memAvailable, ok := readProcMemInfo()
	if !ok || memTotal == 0 {
		return 0
	}
	used := float64(memTotal-memAvailable) / float64(memTotal) * 100
	if used < 0 {
		return 0
	}
	if used > 100 {
		return 100
	}
	return used
}

func readProcMemInfo() (uint64, uint64, bool) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0, false
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	var total uint64
	var available uint64
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "MemTotal:") {
			total = parseMeminfoKB(line)
		} else if strings.HasPrefix(line, "MemAvailable:") {
			available = parseMeminfoKB(line)
		}
		if total > 0 && available > 0 {
			break
		}
	}
	if total == 0 || available == 0 {
		return 0, 0, false
	}
	return total, available, true
}

func parseMeminfoKB(line string) uint64 {
	parts := strings.Fields(line)
	if len(parts) < 2 {
		return 0
	}
	v, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return 0
	}
	return v
}
