package collector

import (
    "github.com/shirou/gopsutil/v3/cpu"
    "pc-monitor-agent/internal/logger"
)

type CPUCollector struct {
	logger logger.Logger
}

type CPUInfo struct {
    Name         string    `json:"name"`
    Temperature  float64   `json:"temperature"`
    UsagePercent float64   `json:"usage_percent"`
    FrequencyMHz float64   `json:"frequency_mhz"`
    CoreCount    int       `json:"core_count"`
    LogicalCores int       `json:"logical_cores"`
}

func NewCPUCollector(log logger.Logger) *CPUCollector {
	return &CPUCollector{logger: log}
}

func (c *CPUCollector) Name() string {
	return "cpu"
}

func (c *CPUCollector) IsAvailable() bool {
	// CPU info is always available on supported platforms
	return true
}

func (c *CPUCollector) Collect() (interface{}, error) {
	info, err := c.getCPUInfo()
	if err != nil {
		return nil, err
	}
	
	return info, nil
}

func (c *CPUCollector) getCPUInfo() (*CPUInfo, error) {
    // Get CPU info
    cpuInfo, err := cpu.Info()
    if err != nil {
        return nil, err
    }
    
    var name string
    var coreCount int
    var logicalCores int
    
    if len(cpuInfo) > 0 {
        name = cpuInfo[0].ModelName
        coreCount = int(cpuInfo[0].Cores)
        // gopsutil does not expose LogicalCores in InfoStat; query via Counts(true)
        lc, err := cpu.Counts(true)
        if err == nil {
            logicalCores = lc
        }
    }
    
    // Get CPU usage
    percent, err := cpu.Percent(0, false)
    if err != nil {
        return nil, err
    }
	
	usagePercent := 0.0
	if len(percent) > 0 {
		usagePercent = percent[0]
	}
	
    // Get CPU frequency from InfoStat (MHz)
    freq := 0.0
    if len(cpuInfo) > 0 {
        freq = cpuInfo[0].Mhz
    }
	
	// Get temperature (platform-specific)
	temperature := c.getCPUTemperature()
	
    return &CPUInfo{
        Name:         name,
        Temperature:  temperature,
        UsagePercent: usagePercent,
        FrequencyMHz: freq,
        CoreCount:    coreCount,
        LogicalCores: logicalCores,
    }, nil
}

func (c *CPUCollector) getCPUTemperature() float64 {
	// This is a placeholder - temperature collection is platform-specific
	// and requires different implementations for Windows and Linux
	// For now, return 0 as we haven't implemented platform-specific collectors yet
	return 0.0
}