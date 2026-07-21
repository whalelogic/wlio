// Package models contains the data structures used in the application.
package models

import (
	"strconv"
	"time"
)

type User struct {
	ID           int64     `db:"id" json:"id"`
	Username     string    `db:"username" json:"username"`
	Email        string    `db:"email" json:"email"`
	LastLoginIP  string    `db:"last_login_ip" json:"last_login_ip"`
	Preferences  string    `db:"preferences" json:"preferences"`
	PasswordHash string    `db:"password_hash" json:"-"`
	IsActive     bool      `db:"is_active" json:"is_active"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

/*
 Some helper methods for the User struct
*/

func (user User) IDString() string {
	return strconv.FormatInt(user.ID, 10)
}

func (user User) UserIP() string {
	return user.LastLoginIP
}

func (user User) IsUserActive() bool {
	return user.IsActive
}

func (user User) GetPreferences() string {
	return user.Preferences
}

type Config struct {
	DSN               string
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
}

type CreateParams struct {
	Username    string
	Email       string
	Password    string
	LastLoginIP string
}
