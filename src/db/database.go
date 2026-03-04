package db

import (
	"database/sql"
	"log"

	"github.com/go-sql-driver/mysql"
)

var Database *sql.DB

func InitDatabase() {
	cfg := mysql.Config{
		User:                 "exam",
		Passwd:               "6Kn2df3mK3BSW45E",
		Net:                  "tcp",
		Addr:                 "localhost:3306",
		DBName:               "exam",
		AllowNativePasswords: true,
	}

	var err error
	Database, err = sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatalf("Cannot connect mysql server: %s", err)
	}
	err = Database.Ping()
	if err != nil {
		log.Fatalf("Cannot ping mysql server: %s", err)
	}
	log.Printf("Database connected successfully")

	_, err = Database.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(32) NOT NULL,
		password VARCHAR(32),
		group_id BIGINT DEFAULT 0,
		idcard VARCHAR(18),
		phone VARCHAR(11),
		status TINYINT
	);`)
	if err != nil {
		log.Fatalf("Cannot create users table: %s", err)
	}
}

func CloseDatabase() {
	if Database != nil {
		Database.Close()
	}
}
