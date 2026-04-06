package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// AppConfig holds the complete application configuration
type AppConfig struct {
	Database   DatabaseConfig   `yaml:"database"`
	Ethereum   EthereumConfig   `yaml:"ethereum"`
	Server     ServerConfig     `yaml:"server"`
	Indexing   IndexingConfig   `yaml:"indexing"`
	Logging    LogConfig        `yaml:"logging"`
	Monitoring MonitoringConfig `yaml:"monitoring"`
}

// EthereumConfig holds Ethereum node configuration
type EthereumConfig struct {
	Networks map[string]EthereumNetworkConfig `yaml:"networks"`
}

// EthereumNetworkConfig holds configuration for a specific Ethereum network
type EthereumNetworkConfig struct {
	ChainID          int64   `yaml:"chain_id"`
	RPCURL           string  `yaml:"rpc_url"`
	WebSocketURL     *string `yaml:"ws_url,omitempty"`
	BlockTimeSeconds int     `yaml:"block_time_seconds" default:"12"`
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Host         string        `yaml:"host" env:"SERVER_HOST" env-default:"0.0.0.0"`
	Port         int           `yaml:"port" env:"SERVER_PORT" env-default:"8080"`
	ReadTimeout  time.Duration `yaml:"read_timeout" env:"SERVER_READ_TIMEOUT" env-default:"30s"`
	WriteTimeout time.Duration `yaml:"write_timeout" env:"SERVER_WRITE_TIMEOUT" env-default:"30s"`
	IdleTimeout  time.Duration `yaml:"idle_timeout" env:"SERVER_IDLE_TIMEOUT" env-default:"60s"`
}

// IndexingConfig holds indexing configuration
type IndexingConfig struct {
	BatchSize        int           `yaml:"batch_size" env:"INDEXING_BATCH_SIZE" env-default:"100"`
	MaxRetries       int           `yaml:"max_retries" env:"INDEXING_MAX_RETRIES" env-default:"3"`
	RetryDelay       time.Duration `yaml:"retry_delay" env:"INDEXING_RETRY_DELAY" env-default:"5s"`
	ReorgDepth       int           `yaml:"reorg_depth" env:"INDEXING_REORG_DEPTH" env-default:"7"`
	PollInterval     time.Duration `yaml:"poll_interval" env:"INDEXING_POLL_INTERVAL" env-default:"12s"`
	MaxBlockLag      int64         `yaml:"max_block_lag" env:"INDEXING_MAX_BLOCK_LAG" env-default:"100"`
	ConcurrentBlocks int           `yaml:"concurrent_blocks" env:"INDEXING_CONCURRENT_BLOCKS" env-default:"5"`
}

// MonitoringConfig holds monitoring configuration
type MonitoringConfig struct {
	HealthCheckInterval time.Duration `yaml:"health_check_interval" env:"MONITORING_HEALTH_CHECK_INTERVAL" env-default:"30s"`
	MetricsPort         int           `yaml:"metrics_port" env:"MONITORING_METRICS_PORT" env-default:"9090"`
	EnablePrometheus    bool          `yaml:"enable_prometheus" env:"MONITORING_ENABLE_PROMETHEUS" env-default:"true"`
	EnableStats         bool          `yaml:"enable_stats" env:"MONITORING_ENABLE_STATS" env-default:"true"`
}

// LoadConfig loads configuration from file and environment variables
func LoadConfig(configPath string) (*AppConfig, error) {
	// Initialize viper
	v := viper.New()

	// Set default values
	setDefaults(v)

	// Bind environment variables
	bindEnvVars(v)

	// If config path is provided, use it
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		// Search for config files in standard locations
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("./configs")
		v.AddConfigPath("/etc/ethereum-indexer/")
		v.AddConfigPath("$HOME/.ethereum-indexer")
	}

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			// Config file was found but another error was produced
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		// Config file not found, but that's OK - we'll use defaults and env vars
	}

	// Unmarshal config
	var cfg AppConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Validate config
	if err := validateConfig(&cfg); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &cfg, nil
}

// setDefaults sets default configuration values
func setDefaults(v *viper.Viper) {
	// Database defaults
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "indexer")
	v.SetDefault("database.password", "indexerpass")
	v.SetDefault("database.name", "indexer_db")
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.max_conns", 10)
	v.SetDefault("database.min_conns", 2)

	// Server defaults
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.read_timeout", "30s")
	v.SetDefault("server.write_timeout", "30s")
	v.SetDefault("server.idle_timeout", "60s")

	// Indexing defaults
	v.SetDefault("indexing.batch_size", 100)
	v.SetDefault("indexing.max_retries", 3)
	v.SetDefault("indexing.retry_delay", "5s")
	v.SetDefault("indexing.reorg_depth", 7)
	v.SetDefault("indexing.poll_interval", "12s")
	v.SetDefault("indexing.max_block_lag", 100)
	v.SetDefault("indexing.concurrent_blocks", 5)

	// Logging defaults
	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.encoding", "console")
	v.SetDefault("logging.output_path", "stdout")
	v.SetDefault("logging.error_path", "stderr")
	v.SetDefault("logging.development", false)

	// Monitoring defaults
	v.SetDefault("monitoring.health_check_interval", "30s")
	v.SetDefault("monitoring.metrics_port", 9090)
	v.SetDefault("monitoring.enable_prometheus", true)
	v.SetDefault("monitoring.enable_stats", true)

	// Ethereum network defaults
	v.SetDefault("ethereum.networks.mainnet.chain_id", 1)
	v.SetDefault("ethereum.networks.mainnet.block_time_seconds", 12)
	v.SetDefault("ethereum.networks.sepolia.chain_id", 11155111)
	v.SetDefault("ethereum.networks.sepolia.block_time_seconds", 12)
	v.SetDefault("ethereum.networks.goerli.chain_id", 5)
	v.SetDefault("ethereum.networks.goerli.block_time_seconds", 12)
}

// bindEnvVars binds environment variables to configuration keys
func bindEnvVars(v *viper.Viper) {
	// Database environment variables
	v.BindEnv("database.host", "DB_HOST")
	v.BindEnv("database.port", "DB_PORT")
	v.BindEnv("database.user", "DB_USER")
	v.BindEnv("database.password", "DB_PASSWORD")
	v.BindEnv("database.name", "DB_NAME")
	v.BindEnv("database.sslmode", "DB_SSLMODE")
	v.BindEnv("database.max_conns", "DB_MAX_CONNS")
	v.BindEnv("database.min_conns", "DB_MIN_CONNS")

	// Server environment variables
	v.BindEnv("server.host", "SERVER_HOST")
	v.BindEnv("server.port", "SERVER_PORT")
	v.BindEnv("server.read_timeout", "SERVER_READ_TIMEOUT")
	v.BindEnv("server.write_timeout", "SERVER_WRITE_TIMEOUT")
	v.BindEnv("server.idle_timeout", "SERVER_IDLE_TIMEOUT")

	// Indexing environment variables
	v.BindEnv("indexing.batch_size", "INDEXING_BATCH_SIZE")
	v.BindEnv("indexing.max_retries", "INDEXING_MAX_RETRIES")
	v.BindEnv("indexing.retry_delay", "INDEXING_RETRY_DELAY")
	v.BindEnv("indexing.reorg_depth", "INDEXING_REORG_DEPTH")
	v.BindEnv("indexing.poll_interval", "INDEXING_POLL_INTERVAL")
	v.BindEnv("indexing.max_block_lag", "INDEXING_MAX_BLOCK_LAG")
	v.BindEnv("indexing.concurrent_blocks", "INDEXING_CONCURRENT_BLOCKS")

	// Logging environment variables
	v.BindEnv("logging.level", "LOG_LEVEL")
	v.BindEnv("logging.encoding", "LOG_ENCODING")
	v.BindEnv("logging.output_path", "LOG_OUTPUT_PATH")
	v.BindEnv("logging.error_path", "LOG_ERROR_PATH")
	v.BindEnv("logging.development", "LOG_DEVELOPMENT")

	// Monitoring environment variables
	v.BindEnv("monitoring.health_check_interval", "MONITORING_HEALTH_CHECK_INTERVAL")
	v.BindEnv("monitoring.metrics_port", "MONITORING_METRICS_PORT")
	v.BindEnv("monitoring.enable_prometheus", "MONITORING_ENABLE_PROMETHEUS")
	v.BindEnv("monitoring.enable_stats", "MONITORING_ENABLE_STATS")

	// Ethereum environment variables
	v.BindEnv("ethereum.networks.mainnet.rpc_url", "ETH_MAINNET_RPC_URL")
	v.BindEnv("ethereum.networks.mainnet.ws_url", "ETH_MAINNET_WS_URL")
	v.BindEnv("ethereum.networks.sepolia.rpc_url", "ETH_SEPOLIA_RPC_URL")
	v.BindEnv("ethereum.networks.sepolia.ws_url", "ETH_SEPOLIA_WS_URL")
	v.BindEnv("ethereum.networks.goerli.rpc_url", "ETH_GOERLI_RPC_URL")
	v.BindEnv("ethereum.networks.goerli.ws_url", "ETH_GOERLI_WS_URL")
}

// validateConfig validates the configuration
func validateConfig(cfg *AppConfig) error {
	// Validate database configuration
	if cfg.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if cfg.Database.Port <= 0 || cfg.Database.Port > 65535 {
		return fmt.Errorf("database port must be between 1 and 65535")
	}
	if cfg.Database.User == "" {
		return fmt.Errorf("database user is required")
	}
	if cfg.Database.Password == "" {
		return fmt.Errorf("database password is required")
	}
	if cfg.Database.Name == "" {
		return fmt.Errorf("database name is required")
	}

	// Validate server configuration
	if cfg.Server.Port <= 0 || cfg.Server.Port > 65535 {
		return fmt.Errorf("server port must be between 1 and 65535")
	}
	if cfg.Server.ReadTimeout <= 0 {
		return fmt.Errorf("server read timeout must be positive")
	}
	if cfg.Server.WriteTimeout <= 0 {
		return fmt.Errorf("server write timeout must be positive")
	}

	// Validate indexing configuration
	if cfg.Indexing.BatchSize <= 0 {
		return fmt.Errorf("indexing batch size must be positive")
	}
	if cfg.Indexing.MaxRetries < 0 {
		return fmt.Errorf("indexing max retries must be non-negative")
	}
	if cfg.Indexing.RetryDelay <= 0 {
		return fmt.Errorf("indexing retry delay must be positive")
	}
	if cfg.Indexing.ReorgDepth < 0 {
		return fmt.Errorf("indexing reorg depth must be non-negative")
	}
	if cfg.Indexing.PollInterval <= 0 {
		return fmt.Errorf("indexing poll interval must be positive")
	}
	if cfg.Indexing.MaxBlockLag < 0 {
		return fmt.Errorf("indexing max block lag must be non-negative")
	}
	if cfg.Indexing.ConcurrentBlocks <= 0 {
		return fmt.Errorf("indexing concurrent blocks must be positive")
	}

	// Validate Ethereum network configurations
	for networkName, networkConfig := range cfg.Ethereum.Networks {
		if networkConfig.RPCURL == "" {
			return fmt.Errorf("RPC URL is required for network %s", networkName)
		}
		if networkConfig.ChainID <= 0 {
			return fmt.Errorf("chain ID must be positive for network %s", networkName)
		}
		if networkConfig.BlockTimeSeconds <= 0 {
			return fmt.Errorf("block time must be positive for network %s", networkName)
		}
	}

	return nil
}

// SaveConfig saves the configuration to a file
func SaveConfig(cfg *AppConfig, path string) error {
	v := viper.New()

	// Convert config to map
	var configMap map[string]interface{}
	// Note: In a real implementation, you would marshal and unmarshal to convert
	// For simplicity, we'll create a basic implementation

	// Set values in viper
	v.Set("database", cfg.Database)
	v.Set("ethereum", cfg.Ethereum)
	v.Set("server", cfg.Server)
	v.Set("indexing", cfg.Indexing)
	v.Set("logging", cfg.Logging)
	v.Set("monitoring", cfg.Monitoring)

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Write config file
	if err := v.WriteConfigAs(path); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// GetConfigPath returns the configuration file path
func GetConfigPath() string {
	// Check environment variable first
	if path := os.Getenv("CONFIG_PATH"); path != "" {
		return path
	}

	// Check common locations
	locations := []string{
		"./configs/config.yaml",
		"./config.yaml",
		"/etc/ethereum-indexer/config.yaml",
		filepath.Join(os.Getenv("HOME"), ".ethereum-indexer/config.yaml"),
	}

	for _, location := range locations {
		if _, err := os.Stat(location); err == nil {
			return location
		}
	}

	// Default to current directory
	return "./configs/config.yaml"
}

// PrintConfig prints the configuration (with sensitive fields masked)
func PrintConfig(cfg *AppConfig, logger *zap.Logger) {
	logger.Info("Loaded configuration",
		zap.String("database.host", cfg.Database.Host),
		zap.Int("database.port", cfg.Database.Port),
		zap.String("database.user", cfg.Database.User),
		zap.String("database.name", cfg.Database.Name),
		zap.String("server.host", cfg.Server.Host),
		zap.Int("server.port", cfg.Server.Port),
		zap.Int("indexing.batch_size", cfg.Indexing.BatchSize),
		zap.Int("indexing.max_retries", cfg.Indexing.MaxRetries),
		zap.String("indexing.retry_delay", cfg.Indexing.RetryDelay.String()),
		zap.Int("indexing.reorg_depth", cfg.Indexing.ReorgDepth),
		zap.String("logging.level", cfg.Logging.Level),
		zap.String("logging.encoding", cfg.Logging.Encoding),
	)

	// Log network configurations (without full URLs for security)
	for networkName, networkConfig := range cfg.Ethereum.Networks {
		// Mask RPC URL for security
		maskedURL := maskURL(networkConfig.RPCURL)
		logger.Debug("Ethereum network configuration",
			zap.String("network", networkName),
			zap.Int64("chain_id", networkConfig.ChainID),
			zap.String("rpc_url", maskedURL),
			zap.Int("block_time_seconds", networkConfig.BlockTimeSeconds),
		)
	}
}

// maskURL masks sensitive parts of a URL
func maskURL(url string) string {
	if url == "" {
		return ""
	}

	// Simple masking: show only protocol and host
	parts := strings.Split(url, "//")
	if len(parts) != 2 {
		return "[masked]"
	}

	protocol := parts[0]
	rest := parts[1]

	// Split host and path
	hostParts := strings.SplitN(rest, "/", 2)
	host := hostParts[0]

	// Mask API keys in URL
	if strings.Contains(host, "@") {
		// URL has credentials, mask them
		userPass := strings.SplitN(host, "@", 2)
		host = "***@" + userPass[1]
	}

	if len(hostParts) > 1 {
		return protocol + "//" + host + "/[masked]"
	}
	return protocol + "//" + host
}
