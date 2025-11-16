package api

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
    "pc-monitor-agent/internal/collector"
)

// Prometheus metrics for Grafana integration
type MetricsCollector struct {
	cpuUsage      prometheus.Gauge
	cpuTemperature prometheus.Gauge
	cpuFrequency  prometheus.Gauge
	
	memoryUsage   prometheus.Gauge
	memoryTotal   prometheus.Gauge
	
	diskUsage     *prometheus.GaugeVec
	diskReadSpeed *prometheus.GaugeVec
	diskWriteSpeed *prometheus.GaugeVec
	
	networkDownload *prometheus.GaugeVec
	networkUpload   *prometheus.GaugeVec
	
	gpuUsage      *prometheus.GaugeVec
	gpuTemperature *prometheus.GaugeVec
	gpuMemoryUsage *prometheus.GaugeVec
}

func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		cpuUsage: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "pc_cpu_usage_percent",
			Help: "CPU usage percentage",
		}),
		cpuTemperature: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "pc_cpu_temperature_celsius",
			Help: "CPU temperature in celsius",
		}),
		cpuFrequency: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "pc_cpu_frequency_mhz",
			Help: "CPU frequency in MHz",
		}),
		memoryUsage: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "pc_memory_usage_percent",
			Help: "Memory usage percentage",
		}),
		memoryTotal: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "pc_memory_total_gb",
			Help: "Total memory in GB",
		}),
		diskUsage: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "pc_disk_usage_percent",
			Help: "Disk usage percentage",
		}, []string{"disk"}),
		diskReadSpeed: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "pc_disk_read_speed_kbs",
			Help: "Disk read speed in KB/s",
		}, []string{"disk"}),
		diskWriteSpeed: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "pc_disk_write_speed_kbs",
			Help: "Disk write speed in KB/s",
		}, []string{"disk"}),
		networkDownload: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "pc_network_download_kbs",
			Help: "Network download speed in KB/s",
		}, []string{"interface"}),
		networkUpload: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "pc_network_upload_kbs",
			Help: "Network upload speed in KB/s",
		}, []string{"interface"}),
		gpuUsage: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "pc_gpu_usage_percent",
			Help: "GPU usage percentage",
		}, []string{"gpu"}),
		gpuTemperature: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "pc_gpu_temperature_celsius",
			Help: "GPU temperature in celsius",
		}, []string{"gpu"}),
		gpuMemoryUsage: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "pc_gpu_memory_usage_percent",
			Help: "GPU memory usage percentage",
		}, []string{"gpu"}),
	}
}

func (m *MetricsCollector) Register() {
	prometheus.MustRegister(
		m.cpuUsage,
		m.cpuTemperature,
		m.cpuFrequency,
		m.memoryUsage,
		m.memoryTotal,
		m.diskUsage,
		m.diskReadSpeed,
		m.diskWriteSpeed,
		m.networkDownload,
		m.networkUpload,
		m.gpuUsage,
		m.gpuTemperature,
		m.gpuMemoryUsage,
	)
}

// Add metrics endpoints to the API server
func (s *Server) setupMetricsRoutes() {
	metrics := NewMetricsCollector()
	metrics.Register()
	
	// Prometheus metrics endpoint
	s.router.GET("/metrics", gin.WrapH(promhttp.Handler()))
	
	// Grafana JSON datasource endpoint
	s.router.GET("/api/grafana", s.handleGrafanaQuery)
	s.router.POST("/api/grafana", s.handleGrafanaQuery)
}

func (s *Server) handleGrafanaQuery(c *gin.Context) {
	var req struct {
		Targets []struct {
			Target string `json:"target"`
		} `json:"targets"`
		Range struct {
			From time.Time `json:"from"`
			To   time.Time `json:"to"`
		} `json:"range"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	response := make([]interface{}, 0)
	
	for _, target := range req.Targets {
		switch target.Target {
        case "cpu_usage":
            if data, err := s.collector.GetData("cpu"); err == nil {
                if cpuData, ok := data.(*collector.CPUInfo); ok {
                    response = append(response, gin.H{
                        "target": "cpu_usage",
                        "datapoints": [][]interface{}{
                            {cpuData.UsagePercent, time.Now().Unix() * 1000},
                        },
                    })
                }
            }
        case "memory_usage":
            if data, err := s.collector.GetData("memory"); err == nil {
                if memData, ok := data.(*collector.MemoryInfo); ok {
                    response = append(response, gin.H{
                        "target": "memory_usage",
                        "datapoints": [][]interface{}{
                            {memData.UsagePercent, time.Now().Unix() * 1000},
                        },
                    })
                }
            }
		// Add more targets as needed
		}
	}
	
	c.JSON(http.StatusOK, response)
}