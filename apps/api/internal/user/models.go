package user

import (
	"time"
)

type User struct {
	ID           int64     `json:"id"`
	PersonID     *int64    `json:"person_id"`
	Username     string    `json:"username"`
	Active       bool      `json:"active"`
	Email        *string   `json:"email"`
	Phone        *string   `json:"phone"`
	CreatedAt    time.Time `json:"created_at"`
	PasswordHash string    `json:"-"`
}

type CreateUser struct {
	User
	Password string `json:"password"`
}

type SearchParams struct {
	Keyword  *string `json:"keyword"`
	Active   *bool   `json:"active"`
	Page     int     `json:"page"`
	PageSize int     `json:"page_size"`
}
