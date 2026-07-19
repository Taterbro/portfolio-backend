package db

import (
	"database/sql"

	_ "github.com/lib/pq"
)

func Connect(url string) error {
	// Or as URL: postgresql://localhost/pqgo
	db, err := sql.Open("postgres", url)
	if err != nil {
		return err
	}
	defer db.Close()

	// db.Open() only creates a connection pool, and doesn't actually establish
	// a connection. To ensure the connection works you need to do *something*
	// with a connection.
	err = db.Ping()
	if err != nil {
		return err
	}
	return nil

}
