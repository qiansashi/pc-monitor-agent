package collector

import (
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"pc-monitor-agent/internal/logger"
)

type FanCollector struct {
	logger logger.Logger
	available bool
}

type FanInfo struct {
	Fans []Fan `json:"fans"`
}

type Fan struct {
	Name     string  `json:"name"`
	SpeedRPM float64 `json:"speed_rpm"`
}

func NewFanCollector(log logger.Logger) *FanCollector {
	collector := &FanCollector{logger: log}
	collector.available = collector.checkAvailability()
	return collector
}

func (f *FanCollector) Name() string {
	return "fans"
}

func (f *FanCollector) IsAvailable() bool {
	return f.available
}

func (f *FanCollector) checkAvailability() bool {
	// Check if sensors command is available (Linux)
	if runtime.GOOS == "linux" {
		_, err := exec.LookPath("sensors")
		return err == nil
	}
	// Windows fan monitoring is more complex and would require WMI or specific drivers
	return false
}

func (f *FanCollector) Collect() (interface{}, error) {
	if !f.available {
		return nil, nil
	}
	
	info, err := f.getFanInfo()
	if err != nil {
		return nil, err
	}
	
	return info, nil
}

func (f *FanCollector) getFanInfo() (*FanInfo, error) {
	fans := make([]Fan, 0)
	
	if runtime.GOOS == "linux" && f.available {
		linuxFans, err := f.getLinuxFanInfo()
		if err != nil {
			f.logger.Warn("Failed to get Linux fan info", "error", err)
		} else {
			fans = append(fans, linuxFans...)
		}
	}
	
	return &FanInfo{Fans: fans}, nil
}

func (f *FanCollector) getLinuxFanInfo() ([]Fan, error) {
	fans := make([]Fan, 0)
	
	// Run sensors command
	cmd := exec.Command("sensors")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	
	// Parse output for fan information
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "fan") && strings.Contains(line, "RPM") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				name := strings.TrimSuffix(parts[0], ":")
				speedStr := strings.Replace(parts[1], "RPM", "", -1)
				speed, err := strconv.ParseFloat(speedStr, 64)
				if err == nil {
					fans = append(fans, Fan{
						Name:     name,
						SpeedRPM: speed,
					})
				}
			}
		}
	}
	
	return fans, nil
}