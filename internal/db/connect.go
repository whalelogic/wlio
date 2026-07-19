package db

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/whalelogic/wlio/models/user"
)

func main() {
	// 1. Get database URL from environment
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		fmt.Println("Error: DATABASE_URL variable is not set.")
		os.Exit(1)
	}

	ctx := context.Background()
	
	// 2. Initialize connection pool
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		fmt.Printf("Connection error: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	// 3. Create the table with optimized data types
	schemaSQL := `
	CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		username VARCHAR(50) UNIQUE NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		last_login_ip INET NOT NULL,
		preferences JSONB DEFAULT '{}'::jsonb,
		is_active BOOLEAN DEFAULT true,
		created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = pool.Exec(ctx, schemaSQL)
	if err != nil {
		fmt.Printf("Failed to create table: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Table 'users' ready.")

	// 4. Insert a user record using parameters to prevent SQL injection
	insertSQL := `
	INSERT INTO users (username, email, last_login_ip, preferences) 
	VALUES ($1, $2, $3, $4)
	RETURNING id, created_at;`

	// Rich structured components for our 'cool' fields
	sampleUsername := "cyber_pioneer"
	sampleEmail := "pioneer@example.com"
	sampleIP := "192.168.1.42" // Works seamlessly with IPv4 or IPv6
	sampleJSONB := `{"theme": "dark", "notifications": {"email": true, "push": false}}`

	var returnedID string
	var returnedCreatedAt time.Time

	err = pool.QueryRow(ctx, insertSQL, sampleUsername, sampleEmail, sampleIP, sampleJSONB).Scan(&returnedID, &returnedCreatedAt)
	if err != nil {
		fmt.Printf("Failed to insert user: %v\n", err)
		os.Exit(1)
	}

	// 5. Display output
	fmt.Printf("\nSuccessfully created user:\n")
	fmt.Printf("ID:         %s\n", returnedID)
	fmt.Printf("Username:   %s\n", sampleUsername)
	fmt.Printf("IP Address: %s\n", sampleIP)
	fmt.Printf("Created At: %s\n", returnedCreatedAt.Format(time.RFC3339))
}
