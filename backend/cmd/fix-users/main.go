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

	// 删除重复 email 用户，仅保留每个 email 最小 id 的行
	result, err := db.Engine().Exec(`
		DELETE t1 FROM users t1
		INNER JOIN users t2
		WHERE t1.id > t2.id AND t1.email = t2.email
	`)
	if err != nil {
		log.Fatalf("Failed to delete duplicate users: %v", err)
	}
	rows, _ := result.RowsAffected()
	fmt.Printf("Deleted %d duplicate user rows\n", rows)

	// 删除重复 username 用户（保留最小 id）
	result, err = db.Engine().Exec(`
		DELETE t1 FROM users t1
		INNER JOIN users t2
		WHERE t1.id > t2.id AND t1.username = t2.username
	`)
	if err != nil {
		log.Fatalf("Failed to delete duplicate username users: %v", err)
	}
	rows, _ = result.RowsAffected()
	fmt.Printf("Deleted %d duplicate username rows\n", rows)

	// 检查 users 表上的现有索引
	rows2, err := db.Engine().QueryString("SHOW INDEX FROM users")
	if err != nil {
		log.Printf("Warning querying indexes: %v", err)
	} else {
		fmt.Println("\n=== Current indexes on users table ===")
		for _, r := range rows2 {
			fmt.Printf("  %s (column: %s, unique: %s)\n", r["Key_name"], r["Column_name"], r["Non_unique"])
		}
	}

	fmt.Println("\nDone. User data cleaned up.")
}
