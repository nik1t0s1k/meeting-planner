package repository

import (
	"log"
	"time"

	"github.com/jmoiron/sqlx"
)

func NewPostgres(dsn string) *sqlx.DB {
	var db *sqlx.DB
	var err error

	for i := 0; i < 5; i++ {
		db, err = sqlx.Connect("postgres", dsn)
		if err == nil {
			return db
		}
		log.Println("DB connection failed, retrying...")
		time.Sleep(2 * time.Second)
	}

	log.Fatal("Failed to connect to DB:", err)
	return nil
}