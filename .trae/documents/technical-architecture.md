# PC Monitor Agent - Technical Architecture Document

## System Architecture

### Overview
The PC Monitor Agent is built using a modular architecture with separate components for hardware data collection, web serving, and client interface. The system follows a layered architecture pattern with clear separation of concerns.

### Architecture Components

#### 1. Data Collection Layer
- **Hardware Collectors**: Platform-specific modules for collecting hardware data
- **Data Aggregator**: Combines data from multiple collectors
- **Cache Manager**: Manages data freshness and reduces system calls

#### 2. Service Layer
- **API Server**: RESTful API endpoints for data access
- **WebSocket Server**: Real-time data streaming to web clients
- **Configuration Manager**: Handles application settings and sampling frequency
- **Logger**: Structured logging with configurable levels

#### 3. Presentation Layer
- **Web Client**: React-based SPA with real-time charts
- **Dashboard Engine**: Customizable layout and widget management
- **Chart Renderer**: Dynamic chart updates using Chart.js

### Technology Stack

#### Backend (Go)
- **Framework**: Gin (HTTP server)
- **WebSocket**: gorilla/websocket
- **Hardware Libraries**:
  - gopsutil (cross-platform system metrics)
  - github.com/shirou/gopsutil (CPU, memory, disk, network)
  - github.com/StackExchange/wmi (Windows-specific)
  - lmsensors (Linux temperature monitoring)

#### Frontend (React + TypeScript)
- **Framework**: React 18
- **Build Tool**: Vite
- **UI Library**: Tailwind CSS
- **Charts**: Chart.js with react-chartjs-2
- **State Management**: Zustand
- **WebSocket Client**: Socket.io-client

#### Deployment
- **Containerization**: Docker with multi-stage builds
- **Package Management**: Go modules for backend, npm/pnpm for frontend

### API Design

#### REST Endpoints
```
GET  /api/health              - Health check
GET  /api/cpu                 - CPU information
GET  /api/memory              - Memory information
GET  /api/gpu                 - GPU information
GET  /api/disks               - Disk information
GET  /api/network             - Network information
GET  /api/fans                - Fan information
GET  /api/pcie                - PCIe device information
GET  /api/system              - All system information
GET  /api/config              - Current configuration
POST /api/config              - Update configuration
GET  /api/logs                - Application logs
```

#### WebSocket Events
```
connect                    - Client connection established
disconnect                 - Client disconnected
hardware_update           - Real-time hardware data updates
config_update             - Configuration changes
error                     - Error notifications
```

### Data Models

#### CPU Information
```go
type CPUInfo struct {
    Name         string    `json:"name"`
    Temperature  float64   `json:"temperature"`
    UsagePercent float64   `json:"usage_percent"`
    FrequencyMHz float64   `json:"frequency_mhz"`
    CoreCount    int       `json:"core_count"`
    Timestamp    time.Time `json:"timestamp"`
}
```

#### Memory Information
```go
type MemoryInfo struct {
    TotalGB      float64   `json:"total_gb"`
    UsedGB       float64   `json:"used_gb"`
    UsagePercent float64   `json:"usage_percent"`
    SpeedMTs     int       `json:"speed_mts"`
    Timestamp    time.Time `json:"timestamp"`
}
```

#### GPU Information
```go
type GPUInfo struct {
    Name              string    `json:"name"`
    Temperature       float64   `json:"temperature"`
    UtilizationPercent float64   `json:"utilization_percent"`
    FrequencyMHz      float64   `json:"frequency_mhz"`
    MemoryTotalGB     float64   `json:"memory_total_gb"`
    MemoryUsedGB      float64   `json:"memory_used_gb"`
    MemoryUsagePercent float64   `json:"memory_usage_percent"`
    Timestamp         time.Time `json:"timestamp"`
}
```

### Cross-Platform Strategy

#### Windows Implementation
- Use WMI for hardware access
- Windows Performance Counters for real-time metrics
- DirectX/WMI for GPU information

#### Linux Implementation
- Use /proc and /sys filesystems
- lm-sensors for temperature data
- nvidia-smi for NVIDIA GPUs
- lspci for PCIe devices

#### ARM Support
- Platform-specific optimizations
- ARM-specific hardware interfaces
- Power efficiency considerations

### Performance Optimization

#### Data Collection
- Cached data with configurable TTL
- Background collectors with staggered intervals
- Minimal system calls through batching
- Platform-specific optimizations

#### Memory Management
- Object pooling for frequent allocations
- Efficient data structures
- Regular garbage collection tuning

#### Web Performance
- Compressed responses (gzip)
- Efficient WebSocket message format
- Client-side data caching
- Lazy loading for dashboard components

### Security Considerations

#### API Security
- Rate limiting for API endpoints
- Input validation and sanitization
- Secure configuration management
- No sensitive data exposure

#### System Access
- Minimal required privileges
- Secure hardware access methods
- No credential storage in application

### Monitoring and Logging

#### Application Metrics
- Request latency and throughput
- Error rates and types
- System resource usage
- Hardware collection success rates

#### Logging Strategy
- Structured JSON logging
- Configurable log levels
- Log rotation and retention
- Error tracking and alerting

### Deployment Architecture

#### Docker Deployment
- Multi-stage build for optimized images
- Alpine Linux base for minimal footprint
- Health checks and restart policies
- Volume mounts for configuration

#### Native Installation
- Platform-specific packages (.deb, .rpm, .msi)
- Service configuration (systemd, Windows Service)
- Configuration file management
- Log file rotation setup

### Scalability Considerations

#### Horizontal Scaling
- Stateless API design
- Configurable data retention
- Load balancer compatibility

#### Resource Management
- Configurable collection intervals
- Adaptive sampling based on system load
- Memory usage monitoring and limits

### Error Handling Strategy

#### Hardware Access Failures
- Graceful degradation
- Fallback data sources
- User notification for critical failures

#### Network Failures
- Automatic reconnection
- Cached data serving
- Offline mode support

### Testing Strategy

#### Unit Testing
- Hardware collector mocking
- API endpoint testing
- Configuration validation

#### Integration Testing
- Cross-platform compatibility
- Real hardware testing
- Performance benchmarking

#### Load Testing
- Concurrent client simulation
- API stress testing
- Resource usage validation