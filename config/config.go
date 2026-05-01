package config

import "flag"

type Config struct {
	Addr    string
	DataDir string
}

func Load() *Config {
	cfg := &Config{}
	flag.StringVar(&cfg.Addr, "addr", ":8080", "HTTP listen address")
	flag.StringVar(&cfg.DataDir, "data", "testdata", "Directory containing CSV data files")
	flag.Parse()
	return cfg
}
