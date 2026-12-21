package main

import (
	"errors"
	"strings"
	"time"
)

var ErrNotFound = errors.New("application not found")

type Application struct {
	ID        int       `json:"id"`
	Role      string    `json:"role"`
	Company   string    `json:"company"`
	Status    string    `json:"status"`
	Notes     string    `json:"notes"`
	AppliedAt time.Time `json:"applied_at"`
}

var validStatuses = map[string]bool{
	"wishlist": true, "applied": true, "interviewing": true, "offered": true, "rejected": true,
}

func (a Application) validate() error {
	switch {
	case strings.TrimSpace(a.Role) == "":
		return errors.New("role is required")
	case strings.TrimSpace(a.Company) == "":
		return errors.New("company is required")
	case !validStatuses[a.Status]:
		return errors.New("invalid status")
	}
	return nil
}
