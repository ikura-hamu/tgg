package repository

import (
	"fmt"
	"path"

	"unknwon.dev/ini/v2"
)

type Config struct {
	Core struct {
		Repositoryformatversion int
	}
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
