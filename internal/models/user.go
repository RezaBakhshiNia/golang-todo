package models

import (
    "time"
    "gorm.io/gorm"
)

type User struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    Username  string         `gorm:"unique;not null" json:"username"`
    Email     string         `gorm:"unique;not null" json:"email"`
    Password  string         `gorm:"not null" json:"-"`
    
    // Profile fields
    Name      string         `json:"name"`
    Bio       string         `json:"bio"`
    Age       int            `json:"age"`
    City      string         `json:"city"`
    Country   string         `json:"country"`
    Work      string         `json:"work"`
    Avatar    string         `json:"avatar"` // URL or base64
    
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
    
    Todos     []Todo         `json:"todos,omitempty"`
    Activities []Activity    `json:"activities,omitempty"`
}