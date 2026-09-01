package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"

	"file-service/handlers"
	"file-service/migrations"
	"file-service/repository"
	"file-service/routers"
	"file-service/services"
)

func main() {
	_ = godotenv.Load()

	dbDSN := os.Getenv("DATABASE_DSN")
	db, err := sql.Open("mysql", dbDSN)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}

	if err := migrations.RunMigrations(db); err != nil {
		log.Fatalf("Migration execution failed: %v", err)
	}

	r2Service, err := services.NewR2Service()
	if err != nil {
		log.Fatalf("R2 initialization failed: %v", err)
	}

	fileRepo := repository.NewFileRepository(db)
	fileService := services.NewFileService(fileRepo, r2Service)
	fileHandler := handlers.NewFileHandler(fileService)

	engine := routers.SetupRouter(fileHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("File service starting on port %s", port)
	if err := engine.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}