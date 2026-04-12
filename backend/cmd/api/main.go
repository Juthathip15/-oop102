package main

import (
	"database/sql"
	"log"
	"net/http"

	"coffee-shop/backend/delivery/http"
	"coffee-shop/backend/repository"
	"coffee-shop/backend/usecase"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Open SQLite connection
	db, err := sql.Open("sqlite3", "./coffee_shop.db")
	if err != nil {
		log.Fatalf("Failed to connect to SQLite: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	coffeeRepo := repository.NewSQLiteCoffeeRepo(db)
	orderRepo := repository.NewSQLiteOrderRepo(db)

	// Initialize usecase
	orderUseCase := usecase.NewOrderUseCase(coffeeRepo, orderRepo)

	// Initialize HTTP handlers
	orderHandler := http.NewOrderHandler(orderUseCase)

	// Setup HTTP routes
	http.HandleFunc("/orders", orderHandler.CreateOrder) // POST /orders
	http.HandleFunc("/orders", orderHandler.GetOrders)  // GET /orders
	http.HandleFunc("/summary", orderHandler.GetSummary) // GET /summary

	// Start HTTP server
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
