package models

import (
	"time"
)

type TodoStatus string

const (
	StatusTodo  TodoStatus = "todo"
	StatusDoing TodoStatus = "doing"
	StatusDone  TodoStatus = "done"
)

type Todo struct {
	ID          uint       `gorm:"primaryKey" json:"id" example:"1"`
	Title       string     `gorm:"not null" json:"title" example:"Buy groceries"`
	Description string     `json:"description" example:"Buy milk, eggs, and bread"`
	Status      TodoStatus `gorm:"default:todo" json:"status" example:"todo" enums:"todo,doing,done"`
	UserID      uint       `gorm:"not null;index" json:"user_id" example:"1"`
	CreatedAt   time.Time  `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt   time.Time  `json:"updated_at" example:"2024-01-01T00:00:00Z"`
	User        User       `gorm:"foreignKey:UserID" json:"-"`
}
