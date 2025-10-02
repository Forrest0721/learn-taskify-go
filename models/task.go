package models

import "time"

type Task struct {
	ID          int       `json:"-" db:"id"`
	TaskId      string    `json:"id" db:"task_id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	IsDone      bool      `json:"isDone" db:"is_done"`
	CreatedAt   time.Time `json:"createdAt,omitempty" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt,omitempty" db:"updated_at"`
}
