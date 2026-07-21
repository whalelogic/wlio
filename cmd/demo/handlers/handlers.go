// Package handlers provides HTTP route handlers for the demo application.
package handlers

import (
	"context"
	"log"

	"github.com/a-h/templ"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/whalelogic/pg-user-service/cmd/demo/template"
	"github.com/whalelogic/pg-user-service/users"
)

// SetupRoutes registers the application's HTTP routes.
func SetupRoutes(app *fiber.App, pool *pgxpool.Pool) {
	// Health Check
	app.Get("/health", APIHealthCheck)

	// Download README.md
	app.Get("/readme", func(c fiber.Ctx) error {
		if err := c.Download("/home/whaler/dev/pg-user-service/README.md"); err != nil {
			log.Printf("Error downloading file: %v", err)
			return c.Status(fiber.StatusInternalServerError).SendString("Error downloading file")
		}
		return nil
	})

	// Database Routes for Admin (User Management)
	app.Get("/", Index)
	app.Get("/users", Users(pool))
	app.Post("/users", CreateUser(pool))

}

func APIHealthCheck(c fiber.Ctx) error {
	return c.SendString("Status: OK (200)")
}
		

// Index renders the application's home page.
func Index(c fiber.Ctx) error {
	return Render(c, template.Index())
}

// Users renders the admin user list.
func Users(pool *pgxpool.Pool) fiber.Handler {
	return func(c fiber.Ctx) error {
		userList, err := users.List(context.Background(), pool)
		if err != nil {
			log.Printf("list users: %v", err)
			return c.Status(fiber.StatusInternalServerError).SendString("Unable to load users")
		}
		return Render(c, template.Users(userList))
	}
}

// CreateUser creates a user from the admin form, then redirects to the list.
func CreateUser(pool *pgxpool.Pool) fiber.Handler {
	return func(c fiber.Ctx) error {
		_, err := users.Create(context.Background(), pool, users.CreateParams{
			Username:    c.FormValue("username"),
			Email:       c.FormValue("email"),
			Password:    c.FormValue("password"),
			LastLoginIP: c.IP(),
		})
		if err != nil {
			log.Printf("create user: %v", err)
			return c.Status(fiber.StatusBadRequest).SendString("Unable to create user")
		}
		return c.Redirect().Status(fiber.StatusSeeOther).To("/users")
	}
}
//
// func DeleteUser(pool *pgxpool.Pool) fiber.Handler {
// 	return func(c fiber.Ctx) error {
// 		userID := c.Params("id")
// 		if err := users.Delete(context.Background(), pool, userID); err != nil {
// 			log.Printf("delete user: %v", err)
// 			return c.Status(fiber.StatusInternalServerError).SendString("Unable to delete user")
// 		}
// 		return c.Redirect().Status(fiber.StatusSeeOther).To("/users")
// 	}
// }

func Render(c fiber.Ctx, component templ.Component) error {
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	if err := component.Render(context.Background(), c.Response().BodyWriter()); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Unable to render page")
	}
	return nil
}
