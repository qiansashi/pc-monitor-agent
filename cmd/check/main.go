package main

import (
    "encoding/json"
    "fmt"
    "time"

    "pc-monitor-agent/internal/collector"
    "pc-monitor-agent/internal/config"
    "pc-monitor-agent/internal/logger"
)

func main() {
    log := logger.New()
    cfg, err := config.Load("config.yaml")
    if err != nil {
        fmt.Println("failed to load config:", err)
        return
    }

    mgr := collector.NewManager(cfg, log)
    if err := mgr.Start(); err != nil {
        fmt.Println("failed to start collector:", err)
        return
    }
    // wait one interval to collect data
    time.Sleep(cfg.Collector.Interval + time.Second)
    data := mgr.GetAllData()
    b, _ := json.MarshalIndent(data, "", "  ")
    fmt.Println(string(b))
    _ = mgr.Stop()
}