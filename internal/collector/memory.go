package collector

import (
	"github.com/shirou/gopsutil/v3/mem"
	"pc-monitor-agent/internal/logger"
)

type MemoryCollector struct {
	logger logger.Logger
}

type MemoryInfo struct {
	TotalGB      float64 `json:"total_gb"`
	UsedGB       float64 `json:"used_gb"`
	FreeGB       float64 `json:"free_gb"`
	UsagePercent float64 `json:"usage_percent"`
	SpeedMTs     int     `json:"speed_mts"`
}

func NewMemoryCollector(log logger.Logger) *MemoryCollector {
	return &MemoryCollector{logger: log}
}

func (m *MemoryCollector) Name() string {
	return "memory"
}

func (m *MemoryCollector) IsAvailable() bool {
	// Memory info is always available
	return true
}

func (m *MemoryCollector) Collect() (interface{}, error) {
	info, err := m.getMemoryInfo()
	if err != nil {
		return nil, err
	}
	
	return info, nil
}

func (m *MemoryCollector) getMemoryInfo() (*MemoryInfo, error) {
	// Get virtual memory statistics
	vmem, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}
	
	// Convert bytes to GB
	totalGB := float64(vmem.Total) / (1024 * 1024 * 1024)
	usedGB := float64(vmem.Used) / (1024 * 1024 * 1024)
	freeGB := float64(vmem.Free) / (1024 * 1024 * 1024)
	
	// Memory speed is platform-specific and requires different approaches
	// For now, we'll return 0 as we haven't implemented platform-specific collectors yet
	speedMTs := 0
	
	return &MemoryInfo{
		TotalGB:      totalGB,
		UsedGB:       usedGB,
		FreeGB:       freeGB,
		UsagePercent: vmem.UsedPercent,
		SpeedMTs:     speedMTs,
	}, nil
}