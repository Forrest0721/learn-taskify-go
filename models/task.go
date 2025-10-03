package models

import "time"

type Task struct {
	ID          int       `json:"-" gorm:"primaryKey;autoIncrement"`
	TaskId      string    `json:"id" gorm:"column:task_id;unique;not null"`
	Title       string    `json:"title" gorm:"column:title;not null"`
	Description string    `json:"description" gorm:"column:description"`
	IsDone      bool      `json:"isDone" gorm:"column:is_done;default:false"`
	CreatedAt   time.Time `json:"createdAt,omitempty" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `json:"updatedAt,omitempty" gorm:"column:updated_at;autoUpdateTime"`
}

// TableName specifies the table name for GORM
func (Task) TableName() string {
	return "tasks"
}
