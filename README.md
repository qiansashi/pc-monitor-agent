# PC Monitor Agent

A cross-platform PC monitoring agent that collects and displays real-time hardware information through a web interface.

## Features

- **Real-time Hardware Monitoring**: CPU, Memory, GPU, Disk, Network, Fans, PCIe devices
- **Cross-platform Support**: Windows and Linux (x86, ARM)
- **Web Interface**: Modern React-based dashboard with real-time charts
- **WebSocket Support**: Live data updates without page refresh
- **Customizable Dashboard**: Adjustable update intervals and themes
- **Grafana Integration**: Export metrics to Grafana for advanced visualization
- **Low Resource Usage**: Optimized for minimal system impact
- **Docker Support**: Easy deployment with Docker and Docker Compose

## Quick Start

### Using Docker (Recommended)

```bash
# Clone the repository
git clone <repository-url>
cd pc-monitor-agent

# Run with Docker Compose
docker-compose up -d

# Access the web interface
open http://localhost:8080

# Access Grafana (optional)
open http://localhost:3000
```

### Building from Source

#### Prerequisites

- Go 1.21 or later
- Node.js 18 or later
- npm or pnpm

#### Build Backend

```bash
# Install Go dependencies
go mod download

# Build the application
go build -o pc-monitor-agent ./cmd/agent

# Run the application
./pc-monitor-agent
```

#### Build Frontend

```bash
# Navigate to web directory
cd web

# Install dependencies
npm install

# Build for production
npm run build

# Start development server
npm run dev
```

## Configuration

The application uses a YAML configuration file. Default configuration:

```yaml
server:
  host: 0.0.0.0
  port: 8080
  read_timeout: 15s
  write_timeout: 15s

logging:
  level: info
  format: json
  file: ""

collector:
  interval: 5s
  enabled_collectors:
    - cpu
    - memory
    - disk
    - network
    - gpu
    - fans
    - pcie
  cache_ttl: 1s

web:
  enabled: true
  static_path: ./web/dist
  theme: dark
  update_interval: 1000
```

## API Endpoints

- `GET /api/health` - Health check
- `GET /api/cpu` - CPU information
- `GET /api/memory` - Memory information
- `GET /api/disk` - Disk information
- `GET /api/network` - Network information
- `GET /api/gpu` - GPU information
- `GET /api/fans` - Fan information
- `GET /api/pcie` - PCIe device information
- `GET /api/system` - All system information
- `GET /api/config` - Current configuration
- `POST /api/config` - Update configuration
- `GET /api/logs` - Application logs
- `WS /api/ws` - WebSocket for real-time updates

## Hardware Requirements

### Supported Platforms
- Windows 10/11 (x86, ARM)
- Linux (Ubuntu, Debian, CentOS, etc.)
- macOS (limited support)

### Hardware Features
- **CPU**: Temperature, usage, frequency, core count
- **Memory**: Usage, total/free capacity, speed
- **GPU**: NVIDIA support (temperature, utilization, memory)
- **Disk**: Usage, I/O speeds, temperature, type detection
- **Network**: Interface monitoring, I/O speeds
- **Fans**: Speed monitoring (Linux with lm-sensors)
- **PCIe**: Device enumeration (Linux with lspci)

## Grafana Integration

The application provides metrics in a format compatible with Grafana. Use the JSON datasource plugin to connect:

1. Install JSON datasource plugin in Grafana
2. Add datasource pointing to `http://pc-monitor-agent:8080/api`
3. Import dashboard JSON from `grafana/dashboards/`

## Development

### Project Structure

```
pc-monitor-agent/
├── cmd/agent/          # Main application entry point
├── internal/           # Internal packages
│   ├── api/           # HTTP API server
│   ├── collector/     # Hardware data collectors
│   ├── config/        # Configuration management
│   └── logger/        # Logging utilities
├── web/               # React frontend
├── docker-compose.yml # Docker deployment
└── Dockerfile         # Container build
```

### Adding New Collectors

1. Create new collector in `internal/collector/`
2. Implement the `Collector` interface
3. Register in `internal/collector/manager.go`
4. Add API endpoint in `internal/api/server.go`
5. Create React component in `web/src/components/`

## Performance

The application is optimized for minimal resource usage:
- CPU usage: < 2%
- Memory usage: < 50MB
- Data collection: Configurable intervals (default 5s)
- Efficient caching with TTL

## Troubleshooting

### Common Issues

1. **Permission denied on Linux**: Run with appropriate privileges or add user to required groups
2. **GPU monitoring not working**: Install NVIDIA drivers and nvidia-smi
3. **Fan monitoring not available**: Install lm-sensors on Linux
4. **WebSocket connection failed**: Check firewall settings and port availability

### Debug Mode

Enable debug logging:
```bash
./pc-monitor-agent --config config.yaml --log-level debug
```

## License

MIT License - see LICENSE file for details

## Contributing

1. Fork the repository
2. Create feature branch
3. Commit changes
4. Push to branch
5. Create Pull Request

## Support

For issues and questions:
- Create GitHub issue
- Check existing documentation
- Review troubleshooting section