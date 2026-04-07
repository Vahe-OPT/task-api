package models

import "time"

type Status string

const (
	TODO        Status = "TODO"
	IN_PROGRESS Status = "IN_PROGRESS"
	DONE        Status = "DONE"
)

type Task struct {
	ID          string
	UserId      string
	Title       string
	Description string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
