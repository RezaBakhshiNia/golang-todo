package models

import (
    "time"
)

type ActivityType string

const (
    ActivityCreateTodo ActivityType = "create_todo"
    ActivityUpdateTodo ActivityType = "update_todo"
    ActivityDeleteTodo ActivityType = "delete_todo"
    ActivityCompleteTodo ActivityType = "complete_todo"
    ActivityLogin      ActivityType = "login"
    ActivityUpdateProfile ActivityType = "update_profile"
)

type Activity struct {
    ID          uint         `gorm:"primaryKey" json:"id"`
    UserID      uint         `gorm:"not null;index" json:"user_id"`
    Type        ActivityType `json:"type"`
    Description string       `json:"description"`
    Metadata    string       `json:"metadata"` // JSON string for extra data
    CreatedAt   time.Time    `json:"created_at"`
    
    User        User         `gorm:"foreignKey:UserID" json:"-"`
}