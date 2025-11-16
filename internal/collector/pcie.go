package collector

import (
	"os/exec"
	"runtime"
	"strings"
	"pc-monitor-agent/internal/logger"
)

type PCIeCollector struct {
	logger logger.Logger
	available bool
}

type PCIeInfo struct {
	Devices []PCIeDevice `json:"devices"`
}

type PCIeDevice struct {
	Name        string `json:"name"`
	Vendor      string `json:"vendor"`
	Device      string `json:"device"`
	Class       string `json:"class"`
	Slot        string `json:"slot"`
}

func NewPCIeCollector(log logger.Logger) *PCIeCollector {
	collector := &PCIeCollector{logger: log}
	collector.available = collector.checkAvailability()
	return collector
}

func (p *PCIeCollector) Name() string {
	return "pcie"
}

func (p *PCIeCollector) IsAvailable() bool {
	return p.available
}

func (p *PCIeCollector) checkAvailability() bool {
	// Check if lspci command is available (Linux)
	if runtime.GOOS == "linux" {
		_, err := exec.LookPath("lspci")
		return err == nil
	}
	// Windows PCIe enumeration would require WMI or specific APIs
	return false
}

func (p *PCIeCollector) Collect() (interface{}, error) {
	if !p.available {
		return nil, nil
	}
	
	info, err := p.getPCIeInfo()
	if err != nil {
		return nil, err
	}
	
	return info, nil
}

func (p *PCIeCollector) getPCIeInfo() (*PCIeInfo, error) {
	devices := make([]PCIeDevice, 0)
	
	if runtime.GOOS == "linux" && p.available {
		linuxDevices, err := p.getLinuxPCIeInfo()
		if err != nil {
			p.logger.Warn("Failed to get Linux PCIe info", "error", err)
		} else {
			devices = append(devices, linuxDevices...)
		}
	}
	
	return &PCIeInfo{Devices: devices}, nil
}

func (p *PCIeCollector) getLinuxPCIeInfo() ([]PCIeDevice, error) {
	devices := make([]PCIeDevice, 0)
	
	// Run lspci command
	cmd := exec.Command("lspci", "-nn")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	
	// Parse output
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		
		slot := parts[0]
		
		// Extract device name (everything between slot and the part with brackets)
		nameStart := strings.Index(line, " ") + 1
		nameEnd := strings.LastIndex(line, "[")
		if nameEnd == -1 {
			nameEnd = len(line)
		}
		
		name := strings.TrimSpace(line[nameStart:nameEnd])
		
		// Extract vendor and device IDs from brackets
		var vendor, device string
		if bracketStart := strings.LastIndex(line, "["); bracketStart != -1 {
			if bracketEnd := strings.LastIndex(line, "]"); bracketEnd != -1 {
				ids := line[bracketStart+1 : bracketEnd]
				idParts := strings.Split(ids, ":")
				if len(idParts) == 2 {
					vendor = strings.TrimSpace(idParts[0])
					device = strings.TrimSpace(idParts[1])
				}
			}
		}
		
		devices = append(devices, PCIeDevice{
			Name:   name,
			Vendor: vendor,
			Device: device,
			Slot:   slot,
		})
	}
	
	return devices, nil
}