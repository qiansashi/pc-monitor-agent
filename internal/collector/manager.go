package collector

import (
	"context"
	"fmt"
	"sync"
	"time"

	"pc-monitor-agent/internal/config"
	"pc-monitor-agent/internal/logger"
)

type Manager struct {
	config    *config.Config
	logger    logger.Logger
	collectors map[string]Collector
	cache     *Cache
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
}

type Collector interface {
	Name() string
	Collect() (interface{}, error)
	IsAvailable() bool
}

type Cache struct {
	data map[string]CacheEntry
	mu   sync.RWMutex
}

type CacheEntry struct {
	Data      interface{}
	Timestamp time.Time
}

func NewManager(cfg *config.Config, log logger.Logger) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Manager{
		config:    cfg,
		logger:    log,
		collectors: make(map[string]Collector),
		cache:     &Cache{data: make(map[string]CacheEntry)},
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (m *Manager) Start() error {
	m.logger.Info("Starting hardware collectors")

	// Initialize collectors based on configuration
	for _, collectorName := range m.config.Collector.EnabledCollectors {
		switch collectorName {
		case "cpu":
			m.collectors["cpu"] = NewCPUCollector(m.logger)
		case "memory":
			m.collectors["memory"] = NewMemoryCollector(m.logger)
		case "disk":
			m.collectors["disk"] = NewDiskCollector(m.logger)
		case "network":
			m.collectors["network"] = NewNetworkCollector(m.logger)
		case "gpu":
			if collector := NewGPUCollector(m.logger); collector.IsAvailable() {
				m.collectors["gpu"] = collector
			}
		case "fans":
			if collector := NewFanCollector(m.logger); collector.IsAvailable() {
				m.collectors["fans"] = collector
			}
		case "pcie":
			if collector := NewPCIeCollector(m.logger); collector.IsAvailable() {
				m.collectors["pcie"] = collector
			}
		default:
			m.logger.Warn("Unknown collector", "name", collectorName)
		}
	}

	// Start collection loop
	m.wg.Add(1)
	go m.collectionLoop()

	return nil
}

func (m *Manager) Stop() error {
	m.logger.Info("Stopping hardware collectors")
	m.cancel()
	m.wg.Wait()
	return nil
}

func (m *Manager) collectionLoop() {
	defer m.wg.Done()
	
	ticker := time.NewTicker(m.config.Collector.Interval)
	defer ticker.Stop()

	// Initial collection
	m.collectAll()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			m.collectAll()
		}
	}
}

func (m *Manager) collectAll() {
	for name, collector := range m.collectors {
		if !collector.IsAvailable() {
			continue
		}

		data, err := collector.Collect()
		if err != nil {
			m.logger.Error("Collection failed", "collector", name, "error", err)
			continue
		}

		m.cache.Set(name, data)
		m.logger.Debug("Data collected", "collector", name)
	}
}

func (m *Manager) GetData(collector string) (interface{}, error) {
	return m.cache.Get(collector)
}

func (m *Manager) GetAllData() map[string]interface{} {
	return m.cache.GetAll()
}

func (c *Cache) Set(key string, data interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.data[key] = CacheEntry{
		Data:      data,
		Timestamp: time.Now(),
	}
}

func (c *Cache) Get(key string) (interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	entry, exists := c.data[key]
	if !exists {
		return nil, fmt.Errorf("no data available for %s", key)
	}
	
	return entry.Data, nil
}

func (c *Cache) GetAll() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	result := make(map[string]interface{})
	for key, entry := range c.data {
		result[key] = entry.Data
	}
	
	return result
}