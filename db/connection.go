package db

import (
	"fmt"
	"os"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
var DSN string

func init() {
	DSN = os.Getenv("DATABASE_URL")
	if DSN == "" {
		data, err := os.ReadFile(".env")
		if err == nil {
			DSN = strings.TrimSpace(string(data))
		}
	}
}

func Connect() error {
	if DSN == "" {
		return fmt.Errorf("database DSN is not configured")
	}

	var err error
	DB, err = gorm.Open(postgres.Open(DSN), &gorm.Config{})
	if err != nil {
		return err
	}
	fmt.Println("Connected to the database successfully!")
	return nil
}
