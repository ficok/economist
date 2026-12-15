package person

import (
	"time"
)

type Person struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Surname   string    `json:"surname"`
	Email     *string   `json:"email"`
	Phone     *string   `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
}

type SearchParams struct {
	Name     *string
	Surname  *string
	Keyword  *string
	Email    *string
	Phone    *string
	Page     int
	PageSize int
}
