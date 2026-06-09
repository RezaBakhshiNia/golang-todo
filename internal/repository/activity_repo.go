package repository

import (
    "time"
    "gorm.io/gorm"
    "todo-app/internal/models"
)

type ActivityRepository struct {
    db *gorm.DB
}

func NewActivityRepository(db *gorm.DB) *ActivityRepository {
    return &ActivityRepository{db: db}
}

func (r *ActivityRepository) Create(activity *models.Activity) error {
    return r.db.Create(activity).Error
}

func (r *ActivityRepository) GetByUserID(userID uint) ([]models.Activity, error) {
    var activities []models.Activity
    err := r.db.Where("user_id = ?", userID).
        Order("created_at desc").
        Find(&activities).Error
    return activities, err
}

func (r *ActivityRepository) GetByUserIDAndDateRange(userID uint, start, end time.Time) ([]models.Activity, error) {
    var activities []models.Activity
    err := r.db.Where("user_id = ? AND created_at BETWEEN ? AND ?", userID, start, end).
        Order("created_at asc").
        Find(&activities).Error
    return activities, err
}

func (r *ActivityRepository) GetByUserIDAndType(userID uint, activityType models.ActivityType) ([]models.Activity, error) {
    var activities []models.Activity
    err := r.db.Where("user_id = ? AND type = ?", userID, activityType).
        Order("created_at desc").
        Find(&activities).Error
    return activities, err
}