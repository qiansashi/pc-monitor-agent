package collector

import (
    "github.com/shirou/gopsutil/v3/net"
    "pc-monitor-agent/internal/logger"
    "time"
    "strings"
)

type NetworkCollector struct {
    logger logger.Logger
    prev   map[string]netSnapshot
}

type NetworkInfo struct {
    Interfaces []NetworkInterface `json:"interfaces"`
}

type NetworkInterface struct {
    Name         string  `json:"name"`
    DownloadKBs  float64 `json:"download_kbs"`
    UploadKBs    float64 `json:"upload_kbs"`
    IPAddress    string  `json:"ip_address"`
    MACAddress   string  `json:"mac_address"`
    IsUp         bool    `json:"is_up"`
    IPv4Addresses []string `json:"ipv4_addresses"`
    IPv6Addresses []string `json:"ipv6_addresses"`
}

type netSnapshot struct {
    recvBytes uint64
    sentBytes uint64
    ts        time.Time
}

func NewNetworkCollector(log logger.Logger) *NetworkCollector {
    return &NetworkCollector{logger: log, prev: make(map[string]netSnapshot)}
}

func (n *NetworkCollector) Name() string {
	return "network"
}

func (n *NetworkCollector) IsAvailable() bool {
	// Network info is always available
	return true
}

func (n *NetworkCollector) Collect() (interface{}, error) {
	info, err := n.getNetworkInfo()
	if err != nil {
		return nil, err
	}
	
	return info, nil
}

func (n *NetworkCollector) getNetworkInfo() (*NetworkInfo, error) {
	// Get network interfaces
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	
    ioCounters, err := net.IOCounters(true)
    if err != nil {
        return nil, err
    }
	
	interfacesList := make([]NetworkInterface, 0)
	
	for _, iface := range interfaces {
		// Skip loopback interfaces
		if iface.Name == "lo" || iface.Name == "Loopback" {
			continue
		}
		
        // Collect IPv4/IPv6 addresses
        var ipAddress string
        var ipv4Addrs []string
        var ipv6Addrs []string
        for _, a := range iface.Addrs {
            addr := a.Addr
            // strip CIDR suffix
            if idx := strings.Index(addr, "/"); idx != -1 {
                addr = addr[:idx]
            }
            if strings.Contains(addr, ":") {
                ipv6Addrs = append(ipv6Addrs, addr)
            } else if strings.Contains(addr, ".") {
                ipv4Addrs = append(ipv4Addrs, addr)
            }
        }
        if len(ipv4Addrs) > 0 {
            ipAddress = ipv4Addrs[0]
        } else if len(ipv6Addrs) > 0 {
            ipAddress = ipv6Addrs[0]
        }
		
        var downloadKBs, uploadKBs float64
        for _, counter := range ioCounters {
            if counter.Name == iface.Name {
                now := time.Now()
                snap, ok := n.prev[iface.Name]
                if ok {
                    dt := now.Sub(snap.ts).Seconds()
                    if dt > 0 {
                        if counter.BytesRecv >= snap.recvBytes {
                            downloadKBs = float64(counter.BytesRecv-snap.recvBytes) / dt / 1024.0
                        }
                        if counter.BytesSent >= snap.sentBytes {
                            uploadKBs = float64(counter.BytesSent-snap.sentBytes) / dt / 1024.0
                        }
                    }
                }
                n.prev[iface.Name] = netSnapshot{recvBytes: counter.BytesRecv, sentBytes: counter.BytesSent, ts: now}
                break
            }
        }
		
        // Determine if interface is up
        isUp := false
        for _, f := range iface.Flags {
            if f == "up" || f == "UP" {
                isUp = true
                break
            }
        }

        interfacesList = append(interfacesList, NetworkInterface{
            Name:        iface.Name,
            DownloadKBs: downloadKBs,
            UploadKBs:   uploadKBs,
            IPAddress:   ipAddress,
            MACAddress:  iface.HardwareAddr,
            IsUp:        isUp,
            IPv4Addresses: ipv4Addrs,
            IPv6Addresses: ipv6Addrs,
        })
    }
	
	return &NetworkInfo{Interfaces: interfacesList}, nil
}