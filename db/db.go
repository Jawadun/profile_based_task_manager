package db

import (
    "database/sql"
    "log"
    _ "github.com/lib/pq"
    "os"
)

var DB *sql.DB

func Init() {
    var err error
    DB, err = sql.Open("postgres", os.Getenv("DATABASE_URL"))
    if err != nil {
        log.Fatal("Cannot connect to DB:", err)
    }

    if err = DB.Ping(); err != nil {
        log.Fatal("Cannot ping DB:", err)
    }

    // Create tables if they don't exist
    _, err = DB.Exec(`
        CREATE TABLE IF NOT EXISTS users (
            id SERIAL PRIMARY KEY,
            username TEXT UNIQUE NOT NULL,
            email TEXT UNIQUE NOT NULL,
            password TEXT NOT NULL,
            role TEXT NOT NULL
        );

        CREATE TABLE IF NOT EXISTS tasks (
            id SERIAL PRIMARY KEY,
            title TEXT NOT NULL,
            description TEXT,
            status TEXT NOT NULL,
            user_id INT REFERENCES users(id) ON DELETE CASCADE
        );
    `)
    if err != nil {
        log.Fatal("Cannot create tables:", err)
    }

    log.Println("Database initialized successfully")
}
