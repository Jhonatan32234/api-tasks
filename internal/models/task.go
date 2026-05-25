package models

import (
    "time"
    "gorm.io/gorm"
)

type Task struct {
    ID          uint           `json:"id" gorm:"primaryKey"`
    UserID      uint           `json:"user_id" gorm:"not null;index"`
    Title       string         `json:"title" gorm:"size:255;not null"`
    Description string         `json:"description" gorm:"type:text"`
    IsCompleted bool           `json:"is_completed" gorm:"default:false"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
    
    // Relación
    User User `json:"-" gorm:"foreignKey:UserID"`
}

// TaskRequest para crear/actualizar tareas
type TaskRequest struct {
    Title       string `json:"title" binding:"required,min=3,max=255"`
    Description string `json:"description" binding:"required,min=10"`
    IsCompleted *bool  `json:"is_completed,omitempty"`
}

// TaskResponse es lo que devolvemos al cliente
type TaskResponse struct {
    ID          uint      `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    IsCompleted bool      `json:"is_completed"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

func (t *Task) ToResponse() TaskResponse {
    return TaskResponse{
        ID:          t.ID,
        Title:       t.Title,
        Description: t.Description,
        IsCompleted: t.IsCompleted,
        CreatedAt:   t.CreatedAt,
        UpdatedAt:   t.UpdatedAt,
    }
}