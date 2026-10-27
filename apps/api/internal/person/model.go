package person

import (
	"time"
)

type Person struct {
	ID        int64
	Name      string
	Surname   string
	CreatedAt time.Time
}
