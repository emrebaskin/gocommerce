package main

import (
	"log"
	"os"

	"github.com/emrebaskin/gocommerce/app/database"
	"github.com/joho/godotenv"
)

func main() {
	// load env (docker-compose env_file already sets env; local için .env)
	_ = godotenv.Load()

	database.Connect()

	r := SetupRouter()
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8000"
	}

	log.Println("Starting server on port", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
