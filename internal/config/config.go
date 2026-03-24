package config

import (
	"flag"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string        `yaml:"env" env-default:"local"`
	Secret   string        `yaml:"secret" env-required:"true"`
	TokenTTL time.Duration `yaml:"token_ttl" env-default:"1h"`
	DB       DBConfig      `yaml:"db"`
	Server   ServerConfig  `yaml:"server"`
}

type DBConfig struct {
	DSN             string        `yaml:"dsn"`
	MaxConns        int32         `yaml:"max_conns" env-default:"20"`
	MinConns        int32         `yaml:"min_conns" env-default:"1"`
	MaxConnLifetime time.Duration `yaml:"max_conn_lifetime" env-default:"10m"`
	MaxConnIdleTime time.Duration `yaml:"max_conn_idletime" env-default:"1h"`
}

type ServerConfig struct {
	Address      string        `yaml:"address" env-default:":8080"`
	ReadTimeout  time.Duration `yaml:"read_timeout" env-default:"5s"`
	WriteTimeout time.Duration `yaml:"write_timeout" env-default:"10s"`
	IdleTimeout  time.Duration `yaml:"idle_timeout" env-default:"120s"`
}

func MustLoad() *Config {
	path := fetchConfigPath()
	if path == "" {
		panic("config path is not provided")
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		panic("config file does not exist at path: " + path)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		panic("failed to read config: " + err.Error())
	}

	if cfg.Env != "local" {
		cfg.DB.DSN = "postgres://" +
			os.Getenv("DB_USER") + ":" +
			os.Getenv("DB_PASSWORD") + "@db:5432/" +
			os.Getenv("DB") + "?sslmode=disable"
	}

	return &cfg
}

func fetchConfigPath() string {
	var res string

	flag.StringVar(&res, "config", "", "Path to config file")
	flag.Parse()

	if res == "" {
		res = os.Getenv("CONFIG_PATH")
	}

	return res
}
