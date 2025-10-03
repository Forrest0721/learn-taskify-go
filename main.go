package main

import (
	"log"
	"os"

	"github.com/KarlMathuthu/taskify-go/database"
	"github.com/KarlMathuthu/taskify-go/routers"
	"github.com/cloudwego/hertz/pkg/app/server"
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

	// Get the port from .env file, Handle errors.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create a new hertz instance.
	h := server.Default(server.WithHostPorts(":" + port))

	// API Routes from routes package
	routers.TasksRoutes(h)

	// Run hertz server
	h.Spin()
}
