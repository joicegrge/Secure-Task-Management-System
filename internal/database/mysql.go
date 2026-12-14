// Package database opens the MySQL connection used by the stores.
package database

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql" // registers the "mysql" driver with database/sql
)

// defaultDSN is used when the DB_DSN environment variable is not set.
// It matches a default XAMPP install: user root, no password, port 3306,
// database secure_task_management.
//   parseTime=true       lets Go read DATETIME columns as time.Time.
//   clientFoundRows=true makes UPDATE report matched rows, so an update that changes nothing still counts as success.
const defaultDSN = "root:@tcp(127.0.0.1:3306)/secure_task_management?parseTime=true&clientFoundRows=true"

// Connect opens the database and checks that it can be reached.
// Set DB_DSN to use a different user, password or database.
func Connect() (*sql.DB, error) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = defaultDSN
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// Limit the number of open connections and recycle old ones.
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(time.Hour)

	// Ping sends a real request so a wrong password or a stopped MySQL server shows up now.
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("could not connect to MySQL (is XAMPP MySQL running?): %w", err)
	}
	return db, nil
}
