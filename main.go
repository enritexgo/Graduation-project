package main

import (
	"Graduation-project/pkg/db"
	"Graduation-project/pkg/server"
	"log"
	"os"
)

func main() {
	dbFile := os.Getenv("TODO_DBFILE")

	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatalf("invalid DB initializing: %v", err)
	}

	server.Run()
}
