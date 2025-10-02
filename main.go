package main

import (
	"log"
	"os"

	"github.com/KarlMathuthu/taskify-go/database"
	"github.com/KarlMathuthu/taskify-go/routers"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	// Load .env file
	if err := godotenv.Load(".env.local"); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}
	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("DB_URL environment variable is required")
	}
	database.PostgreSQLInit(dbUrl)
}

func main() {
	defer database.Close()

	// Get the port  from .env file, Handle errors.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create a new gin instance.
	router := gin.Default()

	// API Routes from routes package
	routers.TasksRoutes(router)

	// Run gin, also catch the error, if it's there then log.Fatal(err)
	err := router.Run(":" + port)
	if err != nil {
		log.Fatal(err)
	}
}
