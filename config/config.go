package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type MenuItem struct {
	Label    string       `yaml:"label"`
	Icon     string       `yaml:"icon"`
	URL      string       `yaml:"url"`
	Children []MenuItem `yaml:"children"`
}

type DatabaseConfig struct {
	Type string `yaml:"type"`
	Path string `yaml:"path"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type MenuConfig struct {
	Items []MenuItem `yaml:"items"`
}

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Menu     MenuConfig     `yaml:"menu"`
}

var AppConfig Config

func LoadConfig() error {
	data, err := os.ReadFile("conf/config.yaml")
	if err != nil {
		return err
	}

	err = yaml.Unmarshal(data, &AppConfig)
	if err != nil {
		return err
	}

	return nil
}
