package domain

import "time"

type Info struct {
	CreatedAt time.Time
	ExpiresAt time.Time
	Source    string
}
