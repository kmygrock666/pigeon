package config

import (
	"time"

	"github.com/spf13/viper"
)

// 環境
const (
	ENVDEV  = "dev"
	ENVTEST = "test"
	ENVPROD = "prod"
)

// Config 應用配置
type Config struct {
	Service      ServiceConfig                `mapstructure:"service"`
	Log          LogConfig                    `mapstructure:"log"`
	Database     map[string]DatabaseConfig    `mapstructure:"database"`
	Redis        map[string]RedisConfig       `mapstructure:"redis"`
	Grpc         map[string]GrpcConfig        `mapstructure:"grpc"`
	HttpClient   map[string]HttpClientConfig  `mapstructure:"http_client"`
	TelegramBots map[string]TelegramBotConfig `mapstructure:"telegram_bots"`
}

// ServiceConfig 服務配置
type ServiceConfig struct {
	Name     string `mapstructure:"name"`
	HTTPPort string `mapstructure:"http_port"`
	GRPCPort string `mapstructure:"grpc_port"`
	Env      string `mapstructure:"env"`
	Domain   string `mapstructure:"domain"`
}

// LogConfig 日誌配置
type LogConfig struct {
	Level string `mapstructure:"level"`
}

// DatabaseConfig 資料庫配置
type DatabaseConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Database        string        `mapstructure:"database"`
	Charset         string        `mapstructure:"charset"`
	Collation       string        `mapstructure:"collation"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	ConnMaxIdletime time.Duration `mapstructure:"conn_max_idletime"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type GrpcConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

type HttpClientConfig struct {
	Host               string `mapstructure:"host"`
	IP                 string `mapstructure:"ip"`
	HTTPS              bool   `mapstructure:"https"`
	TimeOut            int    `mapstructure:"time_out"`
	MaxIdleConn        int    `mapstructure:"max_idle_conn"`
	MaxIdleConnPerHost int    `mapstructure:"max_idle_conn_per_host"`
	Log                bool   `mapstructure:"log"`
}

type TelegramBotConfig struct {
	Token  string   `mapstructure:"token"`
	ChatID []string `mapstructure:"chat_id"`
}

// Load 加載配置
func Load(path string) (*Config, error) {
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
