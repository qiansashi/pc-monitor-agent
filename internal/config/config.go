package config

import (
    "errors"
    "fmt"
    "os"
    "time"

    "github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Logging  LoggingConfig  `mapstructure:"logging"`
	Collector CollectorConfig `mapstructure:"collector"`
	Web      WebConfig      `mapstructure:"web"`
}

type ServerConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	File   string `mapstructure:"file"`
}

type CollectorConfig struct {
	Interval      time.Duration     `mapstructure:"interval"`
	EnabledCollectors []string      `mapstructure:"enabled_collectors"`
	CacheTTL      time.Duration     `mapstructure:"cache_ttl"`
}

type WebConfig struct {
	Enabled       bool   `mapstructure:"enabled"`
	StaticPath    string `mapstructure:"static_path"`
	Theme         string `mapstructure:"theme"`
	UpdateInterval int    `mapstructure:"update_interval"`
}

func Load(configFile string) (*Config, error) {
	viper.SetConfigFile(configFile)
	viper.SetConfigType("yaml")

	// Set defaults
	setDefaults()

	// Read configuration file
    if err := viper.ReadInConfig(); err != nil {
        // If file not found, create default config
        if _, ok := err.(viper.ConfigFileNotFoundError); ok || errors.Is(err, os.ErrNotExist) {
            if err := createDefaultConfig(configFile); err != nil {
                return nil, fmt.Errorf("error creating default config: %w", err)
            }
            // Try reading again
            if err := viper.ReadInConfig(); err != nil {
                return nil, fmt.Errorf("error reading created config file: %w", err)
            }
        } else {
            return nil, fmt.Errorf("error reading config file: %w", err)
        }
    }

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &config, nil
}

func setDefaults() {
	// Server defaults
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.read_timeout", "15s")
	viper.SetDefault("server.write_timeout", "15s")

	// Logging defaults
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "json")
	viper.SetDefault("logging.file", "")

	// Collector defaults
	viper.SetDefault("collector.interval", "5s")
	viper.SetDefault("collector.enabled_collectors", []string{"cpu", "memory", "disk", "network"})
	viper.SetDefault("collector.cache_ttl", "1s")

	// Web defaults
	viper.SetDefault("web.enabled", true)
	viper.SetDefault("web.static_path", "./web/dist")
	viper.SetDefault("web.theme", "dark")
	viper.SetDefault("web.update_interval", 1000)
}

func createDefaultConfig(configFile string) error {
	defaultConfig := `# PC Monitor Agent Configuration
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
`

	return os.WriteFile(configFile, []byte(defaultConfig), 0644)
}