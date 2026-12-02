package main

import (
	"database/sql"
	"log"
)

func openDB() *sql.DB {
	db, err := sql.Open("sqlite", "projecthub.db")
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	const schema = `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			token_hash TEXT NOT NULL UNIQUE,
			expires_at DATETIME NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);

		CREATE TABLE IF NOT EXISTS projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			description TEXT DEFAULT '',
			link TEXT DEFAULT '',
			user_id INTEGER NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users
		);
	`
	// ALTER TABLE projects ADD COLUMN user_id INTEGER REFERENCES users(id);

	if _, err := db.Exec(schema); err != nil {
		log.Fatal(err)
	}

	return db
}
