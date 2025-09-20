package db

import (
	"database/sql"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

var (
	DB     *sql.DB
	schema = `
        CREATE TABLE IF NOT EXISTS scheduler (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            date CHAR(8) NOT NULL DEFAULT "",
            title VARCHAR(255) NOT NULL DEFAULT "",
            comment TEXT NOT NULL DEFAULT "",
            repeat VARCHAR(128) NOT NULL DEFAULT ""
        );
        CREATE INDEX IF NOT EXISTS idx_date ON scheduler(date);
    `
)

// Init инициализирует соединение с базой данных.
// Если файл базы данных не существует, он будет создан с применением схемы из переменной schema.
func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)

	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		log.Print("opening the DB falled:", err)
		return err
	}

	if install {
		_, err = db.Exec(schema)
		if err != nil {
			log.Print("create DB using a schema falled:", err)
			return err
		}
	}
	DB = db
	log.Printf("DB is connected to %s", dbFile)
	return nil
}
