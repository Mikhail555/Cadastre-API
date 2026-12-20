package config

import (
	"errors"
	"os"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	URL, Secret, Port, Mode, Level, Host string
	TTL                                  time.Duration
	Demo                                 bool
}

func Load() (Config, error) {
	v := viper.New()
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	v.AutomaticEnv()
	v.SetDefault("PORT", "8080")
	v.SetDefault("BIND_HOST", "127.0.0.1")
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("MODE", "release")
	v.SetDefault("JWT_TTL", "2h")
	v.SetDefault("SEED_DEMO", true)
	if err := v.ReadInConfig(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, errors.New("Ошибка чтения .env")
	}
	c := Config{v.GetString("DATABASE_URL"), v.GetString("JWT_SECRET"), v.GetString("PORT"), v.GetString("MODE"), v.GetString("LOG_LEVEL"), v.GetString("BIND_HOST"), v.GetDuration("JWT_TTL"), v.GetBool("SEED_DEMO")}
	if len(c.Secret) < 32 || c.URL == "" || c.TTL < time.Minute || (c.Mode != "release" && c.Mode != "debug") {
		return c, errors.New("Проверьте .env: DATABASE_URL, JWT_SECRET (от 32 байт), JWT_TTL и MODE")
	}
	return c, nil
}
