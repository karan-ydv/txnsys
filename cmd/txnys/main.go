package main

import (
	"log"
	"net/http"
	"time"

	_ "txnsys/internal/config"
	"txnsys/internal/controllers"
	"txnsys/internal/service"

	"github.com/gin-gonic/gin"
)

func buildRouter() *gin.Engine {
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	accountsController := controllers.AccountsController{AccountsService: &service.AccountsService{}}
	transactionsController := controllers.TransactionsController{TransactionsService: &service.TransactionsService{}}

	router.GET("/accounts/:account_id", accountsController.GetAccount)
	router.POST("/accounts", accountsController.CreateAccount)
	router.POST("/transactions", transactionsController.CreateTransaction)
	return router
}

func buildHttpServer(addr string, router *gin.Engine) *http.Server {
	s := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	s.IdleTimeout = 5 * time.Second

	return s
}

func main() {
	router := buildRouter()
	server := buildHttpServer("0.0.0.0:8080", router)

	log.Printf("Starting server on %s\n", server.Addr)
	err := server.ListenAndServe()
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
		return
	}
	log.Printf("Server started successfully\n")
}
