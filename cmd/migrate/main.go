package main

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"

	"user-api/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	dsn := cfg.DSN()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("db ping: %v", err)
	}

	schemaPath := "db/sqlc/schema.sql"
	if _, err := os.Stat(schemaPath); os.IsNotExist(err) {
		schemaPath = "db/migrations/000001_create_users_table.up.sql"
	}

	b, err := ioutil.ReadFile(schemaPath)
	if err != nil {
		log.Fatalf("read schema: %v", err)
	}

	sqlStmt := string(b)
	if _, err := db.Exec(sqlStmt); err != nil {
		log.Fatalf("exec schema: %v", err)
	}

	// verify
	rows, err := db.Query("SHOW TABLES LIKE 'users'")
	if err != nil {
		log.Fatalf("verify query: %v", err)
	}
	defer rows.Close()

	exists := false
	for rows.Next() {
		exists = true
	}

	if exists {
		fmt.Println("migration applied: users table exists")
		os.Exit(0)
	}
	fmt.Println("migration applied but users table not found")
}
