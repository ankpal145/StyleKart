package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Configuration struct {
	Name                 string
	Port                 int64
	LogLevel             string
	DataDir              string
	StaleSyncDays        int
	CriticalOversellQty  int
	ReadTimeoutMs        int64
	WriteTimeoutMs       int64
	IdleTimeoutMs        int64
	ShutdownTimeoutMs    int64
	ReconcilerIntervalMs int64
	AlertWebhookURL      string
	AlertMinSeverity     string
}

var cfg *Configuration

func NewConfig(module string) *Configuration {
	c := *cfg
	if module != "" {
		c.Name = c.Name + "-" + module
	}
	return &c
}

func (c *Configuration) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}

func (c *Configuration) ReadTimeout() time.Duration {
	return time.Duration(c.ReadTimeoutMs) * time.Millisecond
}

func (c *Configuration) WriteTimeout() time.Duration {
	return time.Duration(c.WriteTimeoutMs) * time.Millisecond
}

func (c *Configuration) IdleTimeout() time.Duration {
	return time.Duration(c.IdleTimeoutMs) * time.Millisecond
}

func (c *Configuration) ShutdownTimeout() time.Duration {
	return time.Duration(c.ShutdownTimeoutMs) * time.Millisecond
}

func (c *Configuration) StaleSyncThreshold() time.Duration {
	return time.Duration(c.StaleSyncDays) * 24 * time.Hour
}

func (c *Configuration) ReconcilerInterval() time.Duration {
	return time.Duration(c.ReconcilerIntervalMs) * time.Millisecond
}

func (c *Configuration) Validate() error {
	if c.Port <= 0 {
		return fmt.Errorf("port must be > 0, got %d", c.Port)
	}
	if c.DataDir == "" {
		return fmt.Errorf("data_dir must not be empty")
	}
	if c.StaleSyncDays < 1 {
		return fmt.Errorf("stale_sync_days must be >= 1, got %d", c.StaleSyncDays)
	}
	if c.CriticalOversellQty < 1 {
		return fmt.Errorf("critical_oversell_qty must be >= 1, got %d", c.CriticalOversellQty)
	}
	return nil
}

func PanicIfError(err error) {
	if err != nil {
		panic(fmt.Errorf("unable to load config: %w", err))
	}
}

func CheckKey(key string) {
	if !viper.IsSet(key) {
		PanicIfError(fmt.Errorf("%s key is not set", key))
	}
}

func PanicIfErrorForKey(err error, key string) {
	if err != nil {
		PanicIfError(fmt.Errorf("could not parse key: %s. Error: %w", key, err))
	}
}

func GetInt64OrPanic(key string) int64 {
	CheckKey(key)
	v, err := strconv.Atoi(viper.GetString(key))
	PanicIfErrorForKey(err, key)
	return int64(v)
}

func GetIntOrPanic(key string) int {
	CheckKey(key)
	v, err := strconv.Atoi(viper.GetString(key))
	PanicIfErrorForKey(err, key)
	return v
}

func GetStringOrPanic(key string) string {
	CheckKey(key)
	return viper.GetString(key)
}

func Load(commandArgs []string) {
	viper.SetDefault("log_level", "info")
	viper.SetDefault("port", "8080")
	viper.SetDefault("data_dir", "testdata")
	viper.SetDefault("stale_sync_days", "7")
	viper.SetDefault("critical_oversell_qty", "50")
	viper.SetDefault("read_timeout_ms", "5000")
	viper.SetDefault("write_timeout_ms", "10000")
	viper.SetDefault("idle_timeout_ms", "120000")
	viper.SetDefault("shutdown_timeout_ms", "15000")
	viper.SetDefault("name", "stylekart")
	viper.SetDefault("reconciler_interval_ms", "0")
	viper.SetDefault("alert_webhook_url", "")
	viper.SetDefault("alert_min_severity", "critical")

	viper.AutomaticEnv()

	viper.AddConfigPath("./")
	viper.AddConfigPath("./profiles")
	viper.AddConfigPath("../")
	viper.AddConfigPath("../profiles")
	viper.SetConfigType("yaml")

	profile := "static"
	if len(commandArgs) > 2 {
		for _, arg := range commandArgs[2:] {
			if strings.HasPrefix(arg, "-") {
				continue
			}
			profile = arg
			break
		}
	}
	viper.SetConfigName(profile)
	if err := viper.ReadInConfig(); err != nil {
		if profile != "static" {
			fmt.Printf("warning: could not read config file %s: %v (using defaults + env)\n", profile, err)
		} else {
			fmt.Println("info: no config file found, using defaults + env vars")
		}
	}

	cfg = &Configuration{
		Name:                 viper.GetString("name"),
		Port:                 GetInt64OrPanic("port"),
		LogLevel:             GetStringOrPanic("log_level"),
		DataDir:              GetStringOrPanic("data_dir"),
		StaleSyncDays:        GetIntOrPanic("stale_sync_days"),
		CriticalOversellQty:  GetIntOrPanic("critical_oversell_qty"),
		ReadTimeoutMs:        GetInt64OrPanic("read_timeout_ms"),
		WriteTimeoutMs:       GetInt64OrPanic("write_timeout_ms"),
		IdleTimeoutMs:        GetInt64OrPanic("idle_timeout_ms"),
		ShutdownTimeoutMs:    GetInt64OrPanic("shutdown_timeout_ms"),
		ReconcilerIntervalMs: GetInt64OrPanic("reconciler_interval_ms"),
		AlertWebhookURL:      viper.GetString("alert_webhook_url"),
		AlertMinSeverity:     viper.GetString("alert_min_severity"),
	}
}
