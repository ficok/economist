package feature

import (
	"time"
)

type FEATURE struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

type SearchParams struct {
	Keyword  *string
	Page     int
	PageSize int
}
