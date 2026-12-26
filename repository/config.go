package repository

import (
	"fmt"
	"path"

	"unknwon.dev/ini/v2"
)

type Config struct {
	Core *CoreConfig
}

type CoreConfig struct {
	Repositoryformatversion int
	Filemode                bool
	Bare                    bool
}

func ParseConfig(gitDir string) (*Config, error) {
	configFilePath := path.Join(gitDir, "config")
	var conf Config
	err := ini.StrictMapTo(&conf, configFilePath)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &conf, nil
}

func defaultConfig() *Config {
	return &Config{
		Core: &CoreConfig{
			Repositoryformatversion: 0,
			Filemode:                false,
			Bare:                    false,
		},
	}
}
