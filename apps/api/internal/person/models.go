package person

import (
	"time"
)

type Person struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Surname   string    `json:"surname"`
	CreatedAt time.Time `json:"created_at"`
}

type SearchParams struct {
	Name     *string
	Surname  *string
	Keyword  *string
	Page     int
	PageSize int
}
