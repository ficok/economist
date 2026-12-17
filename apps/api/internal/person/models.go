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
	Name           *string `json:"name"`
	Surname        *string `json:"surname"`
	Keyword        *string `json:"keyword"`
	Email          *string `json:"email"`
	Phone          *string `json:"phone"`
	NoAssignedUser *bool   `json:"no_assigned_user"`
	Page           int     `json:"page"`
	PageSize       int     `json:"page_size"`
}
