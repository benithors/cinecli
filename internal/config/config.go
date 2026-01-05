package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	FavoriteCinemas []string `yaml:"favorite_cinemas"`
	DefaultLocation string   `yaml:"default_location"`
}

var defaultConfig = Config{
	FavoriteCinemas: []string{},
	DefaultLocation: "",
}

func ConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "cinecli", "config.yaml")
}

func Load() (*Config, error) {
	path := ConfigPath()
	if path == "" {
		return &defaultConfig, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &defaultConfig, nil
		}
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) Save() error {
	path := ConfigPath()
	if path == "" {
		return nil
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func (c *Config) HasFavorites() bool {
	return len(c.FavoriteCinemas) > 0
}

func (c *Config) IsFavorite(cinemaID string) bool {
	for _, id := range c.FavoriteCinemas {
		if id == cinemaID {
			return true
		}
	}
	return false
}

func (c *Config) AddFavorite(cinemaID string) {
	if !c.IsFavorite(cinemaID) {
		c.FavoriteCinemas = append(c.FavoriteCinemas, cinemaID)
	}
}

func (c *Config) RemoveFavorite(cinemaID string) {
	for i, id := range c.FavoriteCinemas {
		if id == cinemaID {
			c.FavoriteCinemas = append(c.FavoriteCinemas[:i], c.FavoriteCinemas[i+1:]...)
			return
		}
	}
}
