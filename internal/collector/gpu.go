package collector

import (
    "os/exec"
    "runtime"
    "strconv"
    "strings"
    "pc-monitor-agent/internal/logger"
    "bytes"
    "encoding/json"
)

type GPUCollector struct {
    logger logger.Logger
    available bool
    hasNvidia bool
    hasAmd    bool
    hasIntel  bool
}

type GPUInfo struct {
	GPUs []GPU `json:"gpus"`
}

type GPU struct {
	Name              string  `json:"name"`
	Temperature       float64 `json:"temperature"`
	UtilizationPercent float64 `json:"utilization_percent"`
	FrequencyMHz      float64 `json:"frequency_mhz"`
	MemoryTotalGB     float64 `json:"memory_total_gb"`
	MemoryUsedGB      float64 `json:"memory_used_gb"`
	MemoryUsagePercent float64 `json:"memory_usage_percent"`
}

func NewGPUCollector(log logger.Logger) *GPUCollector {
    collector := &GPUCollector{logger: log}
    collector.available = collector.checkAvailability()
    return collector
}

func (g *GPUCollector) Name() string {
	return "gpu"
}

func (g *GPUCollector) IsAvailable() bool {
	return g.available
}

func (g *GPUCollector) checkAvailability() bool {
    if runtime.GOOS == "windows" {
        if _, err := exec.LookPath("nvidia-smi.exe"); err == nil {
            g.hasNvidia = true
            return true
        }
        return false
    }
    // Linux: check vendors
    if _, err := exec.LookPath("nvidia-smi"); err == nil {
        g.hasNvidia = true
    }
    if _, err := exec.LookPath("radeontop"); err == nil {
        g.hasAmd = true
    }
    if _, err := exec.LookPath("intel_gpu_top"); err == nil {
        g.hasIntel = true
    }
    return g.hasNvidia || g.hasAmd || g.hasIntel
}

func (g *GPUCollector) Collect() (interface{}, error) {
	if !g.available {
		return nil, nil
	}
	
	info, err := g.getGPUInfo()
	if err != nil {
		return nil, err
	}
	
	return info, nil
}

func (g *GPUCollector) getGPUInfo() (*GPUInfo, error) {
    gpus := make([]GPU, 0)
    
    // Try to get NVIDIA GPU information using nvidia-smi
    if g.hasNvidia {
        nvidiaGPUs, err := g.getNvidiaGPUInfo()
        if err != nil {
            g.logger.Warn("Failed to get NVIDIA GPU info", "error", err)
        } else {
            gpus = append(gpus, nvidiaGPUs...)
        }
    }
    // AMD via radeontop (Linux)
    if runtime.GOOS == "linux" && g.hasAmd {
        amdGPUs, err := g.getAmdGPUInfo()
        if err != nil {
            g.logger.Warn("Failed to get AMD GPU info", "error", err)
        } else {
            gpus = append(gpus, amdGPUs...)
        }
    }
    // Intel via intel_gpu_top (Linux)
    if runtime.GOOS == "linux" && g.hasIntel {
        intelGPUs, err := g.getIntelGPUInfo()
        if err != nil {
            g.logger.Warn("Failed to get Intel GPU info", "error", err)
        } else {
            gpus = append(gpus, intelGPUs...)
        }
    }
    
    return &GPUInfo{GPUs: gpus}, nil
}

func (g *GPUCollector) getNvidiaGPUInfo() ([]GPU, error) {
    gpus := make([]GPU, 0)
    
    // Run nvidia-smi command
    name := "nvidia-smi"
    if runtime.GOOS == "windows" {
        name = "nvidia-smi.exe"
    }
    cmd := exec.Command(name, "--query-gpu=name,temperature.gpu,utilization.gpu,memory.total,memory.used", "--format=csv,noheader,nounits")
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
		
		parts := strings.Split(line, ", ")
		if len(parts) < 5 {
			continue
		}
		
		name := strings.TrimSpace(parts[0])
		temperature, _ := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		utilization, _ := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
		memoryTotal, _ := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
		memoryUsed, _ := strconv.ParseFloat(strings.TrimSpace(parts[4]), 64)
		
		// Convert memory from MB to GB
		memoryTotalGB := memoryTotal / 1024
		memoryUsedGB := memoryUsed / 1024
		memoryUsagePercent := 0.0
		if memoryTotal > 0 {
			memoryUsagePercent = (memoryUsed / memoryTotal) * 100
		}
		
		gpus = append(gpus, GPU{
			Name:               name,
			Temperature:        temperature,
			UtilizationPercent: utilization,
			FrequencyMHz:       0, // Would need additional query for frequency
			MemoryTotalGB:      memoryTotalGB,
			MemoryUsedGB:       memoryUsedGB,
			MemoryUsagePercent: memoryUsagePercent,
		})
	}
	
	return gpus, nil
}

// AMD GPU info via radeontop (overall utilization only)
func (g *GPUCollector) getAmdGPUInfo() ([]GPU, error) {
    cmd := exec.Command("radeontop", "-d", "-", "-l", "1")
    output, err := cmd.Output()
    if err != nil {
        return nil, err
    }
    util := parseRadeontopUtilization(string(output))
    name := detectGPUNameLinux("AMD")
    return []GPU{{
        Name:               name,
        Temperature:        0,
        UtilizationPercent: util,
        FrequencyMHz:       0,
        MemoryTotalGB:      0,
        MemoryUsedGB:       0,
        MemoryUsagePercent: 0,
    }}, nil
}

// Intel GPU info via intel_gpu_top (prefer JSON)
func (g *GPUCollector) getIntelGPUInfo() ([]GPU, error) {
    // Try JSON output
    cmd := exec.Command("intel_gpu_top", "-J", "-s", "1")
    output, err := cmd.Output()
    var util float64
    if err == nil {
        util = parseIntelGpuTopJSON(output)
    } else {
        // Fallback to text output
        cmdTxt := exec.Command("intel_gpu_top", "-s", "1")
        txtOut, err2 := cmdTxt.Output()
        if err2 != nil {
            return nil, err
        }
        util = parseIntelGpuTopText(string(txtOut))
    }
    name := detectGPUNameLinux("Intel")
    return []GPU{{
        Name:               name,
        Temperature:        0,
        UtilizationPercent: util,
        FrequencyMHz:       0,
        MemoryTotalGB:      0,
        MemoryUsedGB:       0,
        MemoryUsagePercent: 0,
    }}, nil
}

// Helpers
func detectGPUNameLinux(vendorHint string) string {
    // Try lspci VGA line
    if _, err := exec.LookPath("lspci"); err == nil {
        cmd := exec.Command("sh", "-c", "lspci | grep -i 'vga' | head -n 1")
        out, err := cmd.Output()
        if err == nil {
            line := strings.TrimSpace(string(out))
            if line != "" {
                return line
            }
        }
    }
    return vendorHint + " GPU"
}

func parseRadeontopUtilization(out string) float64 {
    // Look for "gpu XX%" token
    fields := strings.Fields(out)
    for i := 0; i < len(fields)-1; i++ {
        if strings.ToLower(fields[i]) == "gpu" && strings.HasSuffix(fields[i+1], "%") {
            p := strings.TrimSuffix(fields[i+1], "%")
            v, _ := strconv.ParseFloat(p, 64)
            return v
        }
    }
    // fallback: scan lines
    for _, line := range strings.Split(out, "\n") {
        if strings.Contains(strings.ToLower(line), "gpu") && strings.Contains(line, "%") {
            parts := strings.Fields(line)
            for _, f := range parts {
                if strings.HasSuffix(f, "%") {
                    p := strings.TrimSuffix(f, "%")
                    v, _ := strconv.ParseFloat(p, 64)
                    if v > 0 {
                        return v
                    }
                }
            }
        }
    }
    return 0
}

func parseIntelGpuTopJSON(out []byte) float64 {
    // Minimal JSON parser: look for top-level "engines" busy avg
    var data map[string]interface{}
    if err := json.Unmarshal(out, &data); err != nil {
        return 0
    }
    // Some versions nest under "clients"/"engines"; we search for any numeric percent
    buf := bytes.NewBuffer(nil)
    _ = json.Compact(buf, out)
    // naive scan: look for "busy":value
    s := buf.String()
    // try to find pattern busy":XX
    idx := strings.Index(s, "busy\":")
    if idx != -1 {
        rest := s[idx+7:]
        // read until non-digit/non-dot
        num := ""
        for i := 0; i < len(rest); i++ {
            ch := rest[i]
            if (ch >= '0' && ch <= '9') || ch == '.' {
                num += string(ch)
            } else {
                break
            }
        }
        v, _ := strconv.ParseFloat(num, 64)
        return v
    }
    return 0
}

func parseIntelGpuTopText(out string) float64 {
    // Look for "busy XX%" token
    for _, line := range strings.Split(out, "\n") {
        low := strings.ToLower(line)
        if strings.Contains(low, "busy") && strings.Contains(line, "%") {
            parts := strings.Fields(line)
            for i := 0; i < len(parts)-1; i++ {
                if strings.ToLower(parts[i]) == "busy" && strings.HasSuffix(parts[i+1], "%") {
                    p := strings.TrimSuffix(parts[i+1], "%")
                    v, _ := strconv.ParseFloat(p, 64)
                    if v >= 0 {
                        return v
                    }
                }
            }
        }
    }
    return 0
}