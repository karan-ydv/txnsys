package main

import (
	"log"

	"txnsys/internal/db"
	"txnsys/internal/server"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db.InitDB()
	srv := server.BuildHTTPServer(server.GetServerAddress(), server.BuildRouter())

	log.Printf("Starting server on %s\n", srv.Addr)
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
		return
	}
	log.Printf("Server started successfully\n")
}
