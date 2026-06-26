package main

import (
	"fmt"
	"log"

	"cloud-platform/backend/internal/shared/config"
	"cloud-platform/backend/internal/shared/db"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := db.Init(cfg.Database); err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}
	defer db.Close()

	// 删除旧表，让 Sync2 重建
	tables := []string{
		"miner_specs",
		"hosted_miner_infos",
		"hosted_miners",
		"direct_miners",
		"miners",
	}
	for _, t := range tables {
		_, err := db.Engine().Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", t))
		if err != nil {
			log.Printf("Warning: failed to drop table %s: %v", t, err)
		} else {
			fmt.Printf("Dropped table: %s\n", t)
		}
	}

	fmt.Println("Done. Now restart the backend to recreate tables.")
}
