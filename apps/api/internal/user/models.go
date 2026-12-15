package user

import (
	"time"
)

type User struct {
	ID        int64     `json:"id"`
	PersonID  int64     `json:"person_id"`
	Username  string    `json:"username"`
	Active    bool      `json:"active"`
	Email     *string   `json:"email"`
	Phone     *string   `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
}

type SearchParams struct {
	Keyword  *string
	Active   *bool
	Page     int
	PageSize int
}
