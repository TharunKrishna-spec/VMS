package models

import (
	"database/sql"
	"fmt"
	"log"
	"vmd/config"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	host, port, user, password, dbname := config.GetDBConfig()
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)
	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}
	if err = DB.Ping(); err != nil {
		log.Fatal("DB ping error:", err)
	}
	log.Println("Connected to PostgreSQL")
}
