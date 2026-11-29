// Package config surenka visus serverio nustatymus vienoje vietoje.
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Addr          string
	DBPath        string
	CookieSecure  bool   // įjungti, kai svetainė pasiekiama per HTTPS
	AdminPassword string // tuščias - 'admin' paskyra nekuriama
}

func Load() (Config, error) {
	cfg := Config{
		Addr:          ":8080",
		DBPath:        "app.db",
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
	}
	if v := os.Getenv("COOKIE_SECURE"); v != "" {
		secure, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("COOKIE_SECURE turi būti true arba false, o ne %q", v)
		}
		cfg.CookieSecure = secure
	}
	return cfg, nil
}
