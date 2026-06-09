package handlers

import (
	"net/http"
	"time"
	"todo-app/internal/database"
	"todo-app/internal/models"
	"todo-app/internal/repository"

	"github.com/gin-gonic/gin"
)

type ActivityHandler struct {
    activityRepo *repository.ActivityRepository
    todoRepo     *repository.TodoRepository
}

func NewActivityHandler() *ActivityHandler {
    return &ActivityHandler{
        activityRepo: repository.NewActivityRepository(database.DB),
        todoRepo:     repository.NewTodoRepository(database.DB),
    }
}

type ActivityResponse struct {
    Date        string `json:"date"`
    Count       int    `json:"count"`
    Level       int    `json:"level"` // 0-4 for heatmap colors
}

// GetActivityHeatmap godoc
// @Summary      Get user activity heatmap
// @Description  Get user's daily activity for GitHub-style contribution graph
// @Tags         Activity
// @Produce      json
// @Security     BearerAuth
// @Param        year query int false "Year (default: current year)"
// @Success      200 {array} ActivityResponse "Activity data for each day"
// @Failure      401 {object} map[string]interface{} "Unauthorized"
// @Router       /profile/activities [get]
func (h *ActivityHandler) GetActivityHeatmap(c *gin.Context) {
    userID := c.GetUint("user_id")
    
    // Get year from query, default to current year
    year := time.Now().Year()
    if yearParam := c.Query("year"); yearParam != "" {
        // Parse year if provided
        if y, err := time.Parse("2006", yearParam); err == nil {
            year = y.Year()
        }
    }
    
    // Get start and end of year
    startDate := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
    endDate := time.Date(year, 12, 31, 23, 59, 59, 0, time.UTC)
    
    // Get activities for the year
    activities, err := h.activityRepo.GetByUserIDAndDateRange(userID, startDate, endDate)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch activities"})
        return
    }
    
    // Count activities per day
    activityMap := make(map[string]int)
    for _, activity := range activities {
        dateKey := activity.CreatedAt.Format("2006-01-02")
        activityMap[dateKey]++
    }
    
    // Generate response for each day of the year
    var response []ActivityResponse
    for d := startDate; d.Before(endDate.AddDate(0, 0, 1)); d = d.AddDate(0, 0, 1) {
        dateKey := d.Format("2006-01-02")
        count := activityMap[dateKey]
        
        // Determine level (0-4) for heatmap
        level := 0
        if count > 0 {
            switch {
            case count >= 20:
                level = 4
            case count >= 10:
                level = 3
            case count >= 5:
                level = 2
            default:
                level = 1
            }
        }
        
        response = append(response, ActivityResponse{
            Date:  dateKey,
            Count: count,
            Level: level,
        })
    }
    
    c.JSON(http.StatusOK, response)
}

// GetActivityStats godoc
// @Summary      Get user activity statistics
// @Description  Get summary statistics of user activities
// @Tags         Activity
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} map[string]interface{} "Activity statistics"
// @Router       /profile/activities/stats [get]
func (h *ActivityHandler) GetActivityStats(c *gin.Context) {
    userID := c.GetUint("user_id")
    
    // Get current year stats
    now := time.Now()
    startOfYear := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
    
    activities, err := h.activityRepo.GetByUserIDAndDateRange(userID, startOfYear, now)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stats"})
        return
    }
    
    // Calculate statistics
    stats := make(map[string]int)
    for _, activity := range activities {
        stats[string(activity.Type)]++
    }
    
    // Get todo counts
    todos, _ := h.todoRepo.GetAllByUserID(userID)
    completedTodos := 0
    for _, todo := range todos {
        if todo.Status == "done" {
            completedTodos++
        }
    }
    
    c.JSON(http.StatusOK, gin.H{
        "total_activities":    len(activities),
        "current_streak":      h.calculateStreak(activities),
        "longest_streak":      h.calculateLongestStreak(activities),
        "activities_by_type":  stats,
        "todos_created":       len(todos),
        "todos_completed":     completedTodos,
        "current_year":        now.Year(),
    })
}

// Helper functions for streak calculation
func (h *ActivityHandler) calculateStreak(activities []models.Activity) int {
    if len(activities) == 0 {
        return 0
    }
    
    // Get unique dates
    dateMap := make(map[string]bool)
    for _, activity := range activities {
        dateKey := activity.CreatedAt.Format("2006-01-02")
        dateMap[dateKey] = true
    }
    
    // Calculate current streak
    streak := 0
    currentDate := time.Now()
    for {
        dateKey := currentDate.Format("2006-01-02")
        if dateMap[dateKey] {
            streak++
            currentDate = currentDate.AddDate(0, 0, -1)
        } else {
            break
        }
    }
    
    return streak
}

func (h *ActivityHandler) calculateLongestStreak(activities []models.Activity) int {
    if len(activities) == 0 {
        return 0
    }
    
    // Get unique dates and sort them
    dateMap := make(map[string]bool)
    for _, activity := range activities {
        dateKey := activity.CreatedAt.Format("2006-01-02")
        dateMap[dateKey] = true
    }
    
    // Convert to slice and sort
    var dates []time.Time
    for dateKey := range dateMap {
        date, _ := time.Parse("2006-01-02", dateKey)
        dates = append(dates, date)
    }
    
    // Sort dates
    for i := 0; i < len(dates)-1; i++ {
        for j := i + 1; j < len(dates); j++ {
            if dates[i].After(dates[j]) {
                dates[i], dates[j] = dates[j], dates[i]
            }
        }
    }
    
    // Calculate longest streak
    longest := 0
    current := 1
    for i := 1; i < len(dates); i++ {
        diff := dates[i].Sub(dates[i-1]).Hours() / 24
        if diff == 1 {
            current++
        } else {
            if current > longest {
                longest = current
            }
            current = 1
        }
    }
    if current > longest {
        longest = current
    }
    
    return longest
}