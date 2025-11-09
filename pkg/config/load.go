package config

import (
	"github.com/BurntSushi/toml"
)

type ConfigFile struct {
	Database  Database   `toml:"database"`
	Protocols []Protocol `toml:"protocols"`
}

func LoadConfig(path string) (ConfigFile, error) {
	var cfg ConfigFile
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return ConfigFile{}, err
	}
	return cfg, nil
}
