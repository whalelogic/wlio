package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		from := c.BaseURL()
		err := c.Download("./text_file.txt")
		if err != nil {
			log.Printf("Error downloading file: %v", err)
			return c.Status(fiber.StatusInternalServerError).SendString("Error downloading file")
		}
		return c.SendString(from)
	})

	port := os.Getenv("PORT")

	log.Printf("Server is running on port %s", port)
	if err := app.Listen(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}

}
