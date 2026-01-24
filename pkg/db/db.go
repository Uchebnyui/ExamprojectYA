package db

import (
	"database/sql"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

var Database *sql.DB

const DateFormat = "20060102"

type Task struct {
	Id      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

const schema = `
CREATE TABLE scheduler(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(255) NOT NULL,
	comment TEXT,
	repeat VARCHAR(128)
);
CREATE INDEX idx_date ON scheduler(date);
`

func Init(DBFile string) error {
	// Используем переменную окружения, если она указана
	if dbPath := os.Getenv("TODO_DBFILE"); dbPath != "" {
		log.Printf("Используем путь к базе данных из переменной окружения: %s", dbPath)
		DBFile = dbPath
	}

	_, err := os.Stat(DBFile)
	install := false
	if err != nil {
		install = true
	}

	Database, err = sql.Open("sqlite", DBFile)
	if err != nil {
		return err
	}

	if install {
		if _, err := Database.Exec(schema); err != nil {
			return err
		}
		log.Println("База данных создана со схемой scheduler.")
	} else {
		log.Println("База данных уже существует")
	}

	return nil
}

func Close() {
	if Database != nil {
		err := Database.Close()
		if err != nil {
			log.Printf("Ошибка при закрытии базы данных: %v", err)
		} else {
			log.Println("Соединение с базой данных закрыто.")
		}
	}
}
