package database

import (
	"database/sql"
	"sync"

	_ "modernc.org/sqlite"
)

var (
	db   *sql.DB
	once sync.Once
)

func Get() *sql.DB {
	return db
}

func Init(path string) error {
	var initErr error
	once.Do(func() {
		var err error
		db, err = sql.Open("sqlite", path+"?_journal_mode=WAL&_foreign_keys=on&_busy_timeout=5000")
		if err != nil {
			initErr = err
			return
		}
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
		if _, err := db.Exec(Schema); err != nil {
			initErr = err
			return
		}
	})
	return initErr
}

func Close() {
	if db != nil {
		db.Close()
	}
}
