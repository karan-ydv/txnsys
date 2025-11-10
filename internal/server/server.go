package server

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"txnsys/internal/controllers"
	"txnsys/internal/service"

	"github.com/gin-gonic/gin"
)

// BuildRouter creates and configures the Gin router
func BuildRouter() *gin.Engine {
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

// BuildHTTPServer creates an HTTP server with the given address and router
func BuildHTTPServer(addr string, router *gin.Engine) *http.Server {
	s := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	s.IdleTimeout = 5 * time.Second

	return s
}

// GetServerAddress returns the server address from environment variable or default
func GetServerAddress() string {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	return fmt.Sprintf("0.0.0.0:%s", port)
}
