package bootstrap

import (
	"os"

	"github.com/Tao309/go-product-monitor/parser"
	"gopkg.in/yaml.v3"
)

func LoadParserConfig() (*parser.Config, error) {
	config := &parser.Config{}

	data, err := os.ReadFile("config/parsers.yaml")
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}
