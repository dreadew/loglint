package loglint

import (
	"os"

	"gopkg.in/yaml.v3"
)

type RulesConfig struct {
	Lowercase       bool `yaml:"lowercase"`
	EnglishOnly     bool `yaml:"english_only"`
	NoSpecialChars  bool `yaml:"no_special_chars"`
	NoSensitiveData bool `yaml:"no_sensitive_data"`
}

type Config struct {
	Rules             RulesConfig `yaml:"rules"`
	SensitivePatterns []string    `yaml:"sensitive_patterns"`
}

func DefaultConfig() *Config {
	return &Config{
		Rules: RulesConfig{
			Lowercase:       true,
			EnglishOnly:     true,
			NoSpecialChars:  true,
			NoSensitiveData: true,
		},
		SensitivePatterns: []string{
			"password",
			"passwd",
			"secret",
			"token",
			"api_key",
			"apikey",
			"credential",
			"private_key",
			"privatekey",
			"access_key",
			"accesskey",
		},
	}
}

func LoadConfig(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
