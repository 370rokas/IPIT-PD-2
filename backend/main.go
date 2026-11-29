package main

import (
	"context"
	"log"
	"pd2/backend/api"
	"pd2/backend/config"
	"pd2/backend/data"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := data.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()

	// Numatytoji 'admin' paskyra; slaptažodis kas paleidimą nustatomas pagal ADMIN_PASSWORD
	if cfg.AdminPassword != "" {
		if err := db.EnsureAdmin(context.Background(), cfg.AdminPassword); err != nil {
			return err
		}
	}

	return api.NewRouter(db, cfg.CookieSecure).Run(cfg.Addr)
}
