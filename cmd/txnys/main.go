package main

import (
	"log"

	_ "txnsys/internal/config"
	"txnsys/internal/server"
)

func main() {
	router := server.BuildRouter()
	srv := server.BuildHTTPServer(server.GetServerAddress(), router)

	log.Printf("Starting server on %s\n", srv.Addr)
	err := srv.ListenAndServe()
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
		return
	}
	log.Printf("Server started successfully\n")
}
