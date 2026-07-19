package models

import (
	"time"
)

type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	LastLoginIP string    `json:"last_login_ip"`
	Preferences string    `json:"preferences"` // JSONB stored as string
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	IPAddress   string    `json:"ip_address"`
}
