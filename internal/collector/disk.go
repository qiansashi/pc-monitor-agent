package collector

import (
    "github.com/shirou/gopsutil/v3/disk"
    "pc-monitor-agent/internal/logger"
    "time"
)

type DiskCollector struct {
    logger logger.Logger
    prev   map[string]ioSnapshot
}

type DiskInfo struct {
    Disks []Disk `json:"disks"`
}

type Disk struct {
    Name         string  `json:"name"`
    TotalGB      float64 `json:"total_gb"`
    UsedGB       float64 `json:"used_gb"`
    FreeGB       float64 `json:"free_gb"`
    UsagePercent float64 `json:"usage_percent"`
    Type         string  `json:"type"`
    ReadSpeedKBs float64 `json:"read_speed_kbs"`
    WriteSpeedKBs float64 `json:"write_speed_kbs"`
    Temperature  float64 `json:"temperature"`
}

type ioSnapshot struct {
    readBytes  uint64
    writeBytes uint64
    ts         time.Time
}

func NewDiskCollector(log logger.Logger) *DiskCollector {
    return &DiskCollector{logger: log, prev: make(map[string]ioSnapshot)}
}

func (d *DiskCollector) Name() string {
	return "disk"
}

func (d *DiskCollector) IsAvailable() bool {
	// Disk info is always available
	return true
}

func (d *DiskCollector) Collect() (interface{}, error) {
	info, err := d.getDiskInfo()
	if err != nil {
		return nil, err
	}
	
	return info, nil
}

func (d *DiskCollector) getDiskInfo() (*DiskInfo, error) {
	// Get disk partitions
	partitions, err := disk.Partitions(false)
	if err != nil {
		return nil, err
	}
	
	disks := make([]Disk, 0)
	
	for _, partition := range partitions {
		// Skip virtual filesystems
		if partition.Fstype == "tmpfs" || partition.Fstype == "devtmpfs" {
			continue
		}
		
		// Get disk usage
		usage, err := disk.Usage(partition.Mountpoint)
		if err != nil {
			d.logger.Warn("Failed to get disk usage", "partition", partition.Mountpoint, "error", err)
			continue
		}
		
		// Convert bytes to GB
		totalGB := float64(usage.Total) / (1024 * 1024 * 1024)
		usedGB := float64(usage.Used) / (1024 * 1024 * 1024)
		freeGB := float64(usage.Free) / (1024 * 1024 * 1024)
		
		// Determine disk type (simplified)
		diskType := "HDD"
		if totalGB < 100 {
			diskType = "SSD" // Assume smaller drives are SSDs
		}
		
		// Get disk I/O statistics
        ioCounters, err := disk.IOCounters(partition.Device)
        var readSpeedKBs, writeSpeedKBs float64
        if err == nil {
            if counter, exists := ioCounters[partition.Device]; exists {
                now := time.Now()
                snap, ok := d.prev[partition.Device]
                if ok {
                    dt := now.Sub(snap.ts).Seconds()
                    if dt > 0 {
                        if counter.ReadBytes >= snap.readBytes {
                            readSpeedKBs = float64(counter.ReadBytes-snap.readBytes) / dt / 1024.0
                        }
                        if counter.WriteBytes >= snap.writeBytes {
                            writeSpeedKBs = float64(counter.WriteBytes-snap.writeBytes) / dt / 1024.0
                        }
                    }
                }
                d.prev[partition.Device] = ioSnapshot{readBytes: counter.ReadBytes, writeBytes: counter.WriteBytes, ts: now}
            }
        }
		
		// Temperature is platform-specific
		temperature := d.getDiskTemperature(partition.Device)
		
		disks = append(disks, Disk{
			Name:          partition.Device,
			TotalGB:       totalGB,
			UsedGB:        usedGB,
			FreeGB:        freeGB,
			UsagePercent:  usage.UsedPercent,
			Type:          diskType,
			ReadSpeedKBs:  readSpeedKBs,
			WriteSpeedKBs: writeSpeedKBs,
			Temperature:   temperature,
		})
	}
	
	return &DiskInfo{Disks: disks}, nil
}

func (d *DiskCollector) getDiskTemperature(device string) float64 {
	// This is a placeholder - disk temperature collection is platform-specific
	// and requires different implementations for Windows and Linux
	return 0.0
}