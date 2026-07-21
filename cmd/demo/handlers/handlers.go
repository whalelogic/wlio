// Package handlers provides HTTP route handlers for the demo application.
package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/whalelogic/pg-user-service/cmd/demo/template"
	"github.com/whalelogic/pg-user-service/users"
)

const maxAdminRows = 100

// Options configures optional demo-only routes.
type Options struct {
	EnableSQLConsole bool
}

// SetupRoutes registers the application's HTTP routes.
func SetupRoutes(app *fiber.App, pool *pgxpool.Pool, options ...Options) {
	config := Options{}
	if len(options) > 0 {
		config = options[0]
	}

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
	app.Get("/users/new", NewUser)
	app.Get("/users/:id", User(pool))
	app.Post("/users", CreateUser(pool))
	app.Post("/users/:id", UpdateUser(pool))
	app.Post("/users/:id/password", UpdateUserPassword(pool))
	app.Post("/users/:id/delete", DeleteUser(pool))
	app.Get("/admin", Admin(pool, config))
	app.Get("/admin/tables/:schema/:table", Table(pool))
	app.Post("/admin/sql", SQLConsole(pool, config))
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

// NewUser renders the create-user form.
func NewUser(c fiber.Ctx) error {
	return Render(c, template.NewUser())
}

// User renders the edit view for a single user.
func User(pool *pgxpool.Pool) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, err := parseUserID(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid user ID")
		}
		user, err := users.Get(context.Background(), pool, userID)
		if err != nil {
			if errors.Is(err, users.ErrUserNotFound) {
				return c.SendStatus(fiber.StatusNotFound)
			}
			log.Printf("get user: %v", err)
			return c.Status(fiber.StatusInternalServerError).SendString("Unable to load user")
		}
		return Render(c, template.EditUser(user))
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

// UpdateUser updates an existing user's editable profile fields.
func UpdateUser(pool *pgxpool.Pool) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, err := parseUserID(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid user ID")
		}
		err = users.Update(context.Background(), pool, userID, users.UpdateParams{
			Username:    c.FormValue("username"),
			Email:       c.FormValue("email"),
			LastLoginIP: c.FormValue("last_login_ip"),
			Preferences: c.FormValue("preferences"),
			IsActive:    c.FormValue("is_active") == "on",
		})
		if err != nil {
			log.Printf("update user: %v", err)
			return c.Status(fiber.StatusBadRequest).SendString("Unable to update user")
		}
		return c.Redirect().Status(fiber.StatusSeeOther).To("/users")
	}
}

// UpdateUserPassword stores a new password hash for a user.
func UpdateUserPassword(pool *pgxpool.Pool) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, err := parseUserID(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid user ID")
		}
		if err := users.SetPassword(context.Background(), pool, userID, c.FormValue("password")); err != nil {
			log.Printf("update user password: %v", err)
			return c.Status(fiber.StatusBadRequest).SendString("Unable to update user password")
		}
		return c.Redirect().Status(fiber.StatusSeeOther).To("/users")
	}
}

// DeleteUser permanently removes a user account.
func DeleteUser(pool *pgxpool.Pool) fiber.Handler {
	return func(c fiber.Ctx) error {
		userID, err := parseUserID(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid user ID")
		}
		if err := users.Delete(context.Background(), pool, userID); err != nil {
			log.Printf("delete user: %v", err)
			return c.Status(fiber.StatusBadRequest).SendString("Unable to delete user")
		}
		return c.Redirect().Status(fiber.StatusSeeOther).To("/users")
	}
}

func parseUserID(value string) (int64, error) {
	userID, err := strconv.ParseInt(value, 10, 64)
	if err != nil || userID < 1 {
		return 0, fmt.Errorf("invalid user ID")
	}
	return userID, nil
}

// Admin renders the database table browser and optional SQL console.
func Admin(pool *pgxpool.Pool, options Options) fiber.Handler {
	return func(c fiber.Ctx) error {
		tables, err := listTables(context.Background(), pool)
		if err != nil {
			log.Printf("list database tables: %v", err)
			return c.Status(fiber.StatusInternalServerError).SendString("Unable to load database tables")
		}
		return Render(c, template.Admin(template.AdminData{
			Tables:            tables,
			SQLConsoleEnabled: options.EnableSQLConsole,
		}))
	}
}

// Table displays the first rows of a database table.
func Table(pool *pgxpool.Pool) fiber.Handler {
	return func(c fiber.Ctx) error {
		table := template.DatabaseTable{
			Schema: c.Params("schema"),
			Name:   c.Params("table"),
		}
		result, err := browseTable(context.Background(), pool, table)
		if err != nil {
			log.Printf("browse database table: %v", err)
			return c.Status(fiber.StatusNotFound).SendString("Unable to load database table")
		}
		return Render(c, template.Table(table, result))
	}
}

// SQLConsole executes a single SQL statement only when explicitly enabled for
// the local demo process.
func SQLConsole(pool *pgxpool.Pool, options Options) fiber.Handler {
	return func(c fiber.Ctx) error {
		if !options.EnableSQLConsole {
			return c.SendStatus(fiber.StatusNotFound)
		}

		query := strings.TrimSpace(c.FormValue("query"))
		result := executeSQL(context.Background(), pool, query)
		tables, err := listTables(context.Background(), pool)
		if err != nil {
			log.Printf("list database tables after SQL execution: %v", err)
			return c.Status(fiber.StatusInternalServerError).SendString("Unable to load database tables")
		}
		return Render(c, template.Admin(template.AdminData{
			Tables:            tables,
			SQLConsoleEnabled: true,
			Query:             query,
			Result:            result,
		}))
	}
}

func listTables(ctx context.Context, pool *pgxpool.Pool) ([]template.DatabaseTable, error) {
	if pool == nil {
		return nil, fmt.Errorf("PostgreSQL pool is nil")
	}

	rows, err := pool.Query(ctx, `
		SELECT table_schema, table_name
		FROM information_schema.tables
		WHERE table_type = 'BASE TABLE'
			AND table_schema NOT IN ('information_schema', 'pg_catalog')
		ORDER BY table_schema, table_name`)
	if err != nil {
		return nil, fmt.Errorf("query database tables: %w", err)
	}
	defer rows.Close()

	tables := make([]template.DatabaseTable, 0)
	for rows.Next() {
		var table template.DatabaseTable
		if err := rows.Scan(&table.Schema, &table.Name); err != nil {
			return nil, fmt.Errorf("scan database table: %w", err)
		}
		tables = append(tables, table)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate database tables: %w", err)
	}
	return tables, nil
}

func browseTable(ctx context.Context, pool *pgxpool.Pool, table template.DatabaseTable) (template.QueryResult, error) {
	if pool == nil {
		return template.QueryResult{}, fmt.Errorf("PostgreSQL pool is nil")
	}
	if table.Schema == "" || table.Name == "" {
		return template.QueryResult{}, fmt.Errorf("table schema and name are required")
	}

	columns, err := visibleColumns(ctx, pool, table)
	if err != nil {
		return template.QueryResult{}, err
	}
	if len(columns) == 0 {
		return template.QueryResult{}, fmt.Errorf("table %s.%s has no browseable columns", table.Schema, table.Name)
	}

	identifier := pgx.Identifier{table.Schema, table.Name}.Sanitize()
	quotedColumns := make([]string, len(columns))
	for index, column := range columns {
		quotedColumns[index] = pgx.Identifier{column}.Sanitize()
	}
	rows, err := pool.Query(ctx, fmt.Sprintf(
		"SELECT %s FROM %s LIMIT %d",
		strings.Join(quotedColumns, ", "),
		identifier,
		maxAdminRows,
	))
	if err != nil {
		return template.QueryResult{}, fmt.Errorf("query table %s: %w", identifier, err)
	}
	result, err := collectRows(rows)
	if err != nil {
		return template.QueryResult{}, err
	}
	return result, nil
}

func visibleColumns(ctx context.Context, pool *pgxpool.Pool, table template.DatabaseTable) ([]string, error) {
	rows, err := pool.Query(ctx, `
		SELECT column_name
		FROM information_schema.columns
		WHERE table_schema = $1 AND table_name = $2
		ORDER BY CASE WHEN column_name = 'id' THEN 0 ELSE 1 END, ordinal_position`, table.Schema, table.Name)
	if err != nil {
		return nil, fmt.Errorf("query table columns: %w", err)
	}
	defer rows.Close()

	columns := make([]string, 0)
	for rows.Next() {
		var column string
		if err := rows.Scan(&column); err != nil {
			return nil, fmt.Errorf("scan table column: %w", err)
		}
		if !isSensitiveColumn(column) {
			columns = append(columns, column)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate table columns: %w", err)
	}
	return columns, nil
}

func isSensitiveColumn(column string) bool {
	name := strings.ToLower(column)
	for _, fragment := range []string{"password", "secret", "token", "credential", "api_key", "apikey", "private_key"} {
		if strings.Contains(name, fragment) {
			return true
		}
	}
	return false
}

func executeSQL(ctx context.Context, pool *pgxpool.Pool, query string) template.QueryResult {
	if pool == nil {
		return template.QueryResult{Error: "PostgreSQL pool is nil"}
	}
	if query == "" {
		return template.QueryResult{Error: "Enter a SQL statement."}
	}

	keyword := strings.ToUpper(strings.Fields(query)[0])
	if keyword == "SELECT" || keyword == "SHOW" || keyword == "VALUES" || keyword == "EXPLAIN" || keyword == "WITH" {
		rows, err := pool.Query(ctx, query)
		if err != nil {
			return template.QueryResult{Error: err.Error()}
		}
		result, err := collectRows(rows)
		if err != nil {
			return template.QueryResult{Error: err.Error()}
		}
		if len(result.Columns) == 0 {
			result.Message = rows.CommandTag().String()
		}
		return result
	}

	tag, err := pool.Exec(ctx, query)
	if err != nil {
		return template.QueryResult{Error: err.Error()}
	}
	return template.QueryResult{Message: tag.String()}
}

func collectRows(rows pgx.Rows) (template.QueryResult, error) {
	defer rows.Close()

	fields := rows.FieldDescriptions()
	result := template.QueryResult{
		Columns: make([]string, len(fields)),
		Rows:    make([][]string, 0),
	}
	for index, field := range fields {
		result.Columns[index] = field.Name
	}

	for rows.Next() {
		values := make([]any, len(fields))
		destinations := make([]any, len(fields))
		for index := range values {
			destinations[index] = &values[index]
		}
		if err := rows.Scan(destinations...); err != nil {
			return template.QueryResult{}, fmt.Errorf("scan query row: %w", err)
		}
		if len(result.Rows) == maxAdminRows {
			result.Truncated = true
			break
		}

		row := make([]string, len(values))
		for index, value := range values {
			row[index] = formatValue(value)
		}
		result.Rows = append(result.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return template.QueryResult{}, fmt.Errorf("iterate query rows: %w", err)
	}
	return result, nil
}

func formatValue(value any) string {
	switch value := value.(type) {
	case nil:
		return "NULL"
	case pgtype.UUID:
		if !value.Valid {
			return "NULL"
		}
		return value.String()
	case []byte:
		return string(value)
	default:
		return fmt.Sprint(value)
	}
}

func Render(c fiber.Ctx, component templ.Component) error {
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	if err := component.Render(context.Background(), c.Response().BodyWriter()); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Unable to render page")
	}
	return nil
}
