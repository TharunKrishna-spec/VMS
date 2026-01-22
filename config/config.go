package config

import (
	"os"
)

func LoadEnv() {
	// ...existing code...
	os.Setenv("VMS_STORAGE_PATH", "recordings")
}

func GetDBConfig() (host, port, user, password, dbname string) {
	host = os.Getenv("DB_HOST")
	port = os.Getenv("DB_PORT")
	user = os.Getenv("DB_USER")
	password = os.Getenv("DB_PASSWORD")
	dbname = os.Getenv("DB_NAME")
	return
}
