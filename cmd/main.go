package main

import (
	"fmt"
	"log"
	"net/http"

	"diceus-test/internal/config"
	"diceus-test/internal/handler"
	"diceus-test/internal/repository"
	"diceus-test/internal/service"
	"diceus-test/pkg/database"
	"diceus-test/pkg/redis"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	cfg := config.Load()

	db, err := database.NewMySQLConnection(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	redisClient := redis.NewRedisClient(&cfg.Redis)
	defer redisClient.Close()

	messageRepo := repository.NewMessageRepository(db)
	messageService := service.NewMessageService(messageRepo, redisClient, cfg)
	messageHandler := handler.NewMessageHandler(messageService)

	router := mux.NewRouter()

	api := router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/messages/start", messageHandler.StartMessageSending).Methods("POST")
	api.HandleFunc("/messages/stop", messageHandler.StopMessageSending).Methods("POST")
	api.HandleFunc("/messages/status", messageHandler.GetServiceStatus).Methods("GET")
	api.HandleFunc("/messages/sent", messageHandler.GetSentMessages).Methods("GET")

	router.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8081/docs/doc.json"),
	))
	router.PathPrefix("/docs/").Handler(http.StripPrefix("/docs/", http.FileServer(http.Dir("./docs/"))))

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	log.Printf("Server starting on port %d", cfg.Server.Port)

	if err := messageService.Start(); err != nil {
		log.Printf("Warning: Failed to auto-start message service: %v", err)
	}

	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.Server.Port), router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}