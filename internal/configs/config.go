package configs

import (
	"encoding/json"
	"io"
	"os"
	"strings"
)

type PluginsConfig struct {
	Path string `json:"path"`
}

type ServerConfig struct {
	Port int `json:"port"`
}

type Config struct {
	ServerConfig  ServerConfig  `json:"server"`
	PluginsConfig PluginsConfig `json:"plugins"`
}

func Read() (*Config, error) {
	configs, fileErr := os.Open("config.json")
	if fileErr != nil {
		return nil, fileErr
	}
	defer configs.Close()

	bytes, readErr := io.ReadAll(configs)
	if readErr != nil {
		return nil, readErr
	}

	return fromJson(bytes)
}

func fromJson(config []byte) (*Config, error) {
	var c Config
	err := json.Unmarshal(config, &c)
	if err != nil {
		return nil, err
	}

	applyDefaults(&c)
	return &c, nil
}

func applyDefaults(c *Config) {
	if c.ServerConfig.Port == 0 {
		c.ServerConfig.Port = 8090
	}
	if len(strings.TrimSpace(c.PluginsConfig.Path)) == 0 {
		c.PluginsConfig.Path = "."
	}
}
