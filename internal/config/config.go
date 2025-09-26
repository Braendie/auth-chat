package config

import "log"

type Config struct {
	Server Server `yaml:"server" env-required:"true"`
}

type Server struct {
	Host string `yaml:"host" env-required:"true"`
	Port int    `yaml:"port" env-required:"true"`
}

func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		log.Fatal(err)
	}

	return cfg
}

func Load() (*Config, error) {
	return &Config{
		Server: Server{
			Host: "localhost",
			Port: 8080,
		},
	}, nil
}
