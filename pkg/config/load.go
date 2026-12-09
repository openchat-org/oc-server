package config

import (
	"fmt"

	"github.com/spf13/viper"
)

func Load[T any](path string) (*T, error) {
	if path == "" {
		return nil, fmt.Errorf("config: path is empty")
	}

	cfg := new(T)

	vp := viper.New()
	vp.SetConfigFile(path)
	vp.SetConfigType("yaml")

	if err := vp.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}

	if err := vp.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("config: unmarshal %s: %w", path, err)
	}

	return cfg, nil
}
