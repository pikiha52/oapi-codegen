package bootstrap

import (
	"oapi-codegen/config"
	"os"

	"github.com/gofiber/fiber/v2/log"
	"gopkg.in/yaml.v3"
)

func InitConfig() (*config.Config, error) {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yml"
	}

	yamlFile, err := os.ReadFile(configPath)
	if err != nil {
		log.Errorf("failed reading config file %s: %v", configPath, err)
		return nil, err
	}

	var cfg config.Config
	if err := yaml.Unmarshal(yamlFile, &cfg); err != nil {
		log.Errorf("error unmarshaling YAML: %v", err)
		return nil, err
	}

	return &cfg, nil
}
