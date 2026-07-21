package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/whalelogic/pg-user-service/cmd/demo/handlers"
	"github.com/whalelogic/pg-user-service/config"
	"github.com/whalelogic/pg-user-service/db"
)

//go:embed static
var staticFiles embed.FS

func main() {
	cfg, err := config.LoadDatabase()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := db.Open(ctx, db.Config{DSN: cfg.DatabaseURL})
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer pool.Close()

	if err := db.HealthCheck(ctx, pool); err != nil {
		log.Fatalf("check database: %v", err)
	}
	if err := db.MigrateUserSchema(ctx, pool); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	app := fiber.New()
	app.Use("/static", static.New("static", static.Config{FS: staticFiles}))

	handlers.SetupRoutes(app, pool, handlers.Options{
		EnableSQLConsole: os.Getenv("DEMO_ENABLE_SQL_CONSOLE") == "true",
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	address := fmt.Sprintf(":%s", port)
	log.Printf("Server is listening on %s", address)
	if err := app.Listen(address); err != nil {
		log.Fatalf("start server: %v", err)
	}
}
