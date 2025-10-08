package db

import "fmt"

type Config struct {
	URI         string `yaml:"URI"`
	Username    string `yaml:"Username"`
	Password    string `yaml:"Password"`
	Database    string `yaml:"Database"`
	DialTimeout int    `yaml:"DialTimeout"`
	MaxPool     int    `yaml:"MaxPool"`
	MinPool     int    `yaml:"MinPool"`
}

func (c *Config) DSN() string {
	if c.Username == "" || c.Password == "" {
		return c.URI
	}
	return fmt.Sprintf(c.URI, c.Username, c.Password)
}
