package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"

	"internal-transfers/database"
	"internal-transfers/handlers"
)

func main() {
	db, err := database.NewDBFromEnv()
	if err != nil {
		log.Fatalf("failed to connect to DB: %v", err)
	}
	defer db.Close()

	accountRepo := database.NewAccountRepository(db)
	transactionRepo := database.NewTransactionRepository(db)

	accountHandler := handlers.NewAccountHandler(accountRepo)
	transactionHandler := handlers.NewTransactionHandler(transactionRepo)

	r := chi.NewRouter()
	accountHandler.RegisterRoutes(r)
	transactionHandler.RegisterRoutes(r)

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
