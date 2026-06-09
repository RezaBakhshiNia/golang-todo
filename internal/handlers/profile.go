package handlers

import (
    "net/http"
    "time"
    "encoding/json"
    "github.com/gin-gonic/gin"
    "todo-app/internal/database"
    "todo-app/internal/models"
    "todo-app/internal/repository"
)

type ProfileHandler struct {
    userRepo     *repository.UserRepository
    activityRepo *repository.ActivityRepository
}

func NewProfileHandler() *ProfileHandler {
    return &ProfileHandler{
        userRepo:     repository.NewUserRepository(database.DB),
        activityRepo: repository.NewActivityRepository(database.DB),
    }
}

type UpdateProfileRequest struct {
    Name    string `json:"name"`
    Bio     string `json:"bio"`
    Age     int    `json:"age"`
    City    string `json:"city"`
    Country string `json:"country"`
    Work    string `json:"work"`
    Avatar  string `json:"avatar"`
}

type ProfileResponse struct {
    ID        uint      `json:"id"`
    Username  string    `json:"username"`
    Email     string    `json:"email"`
    Name      string    `json:"name"`
    Bio       string    `json:"bio"`
    Age       int       `json:"age"`
    City      string    `json:"city"`
    Country   string    `json:"country"`
    Work      string    `json:"work"`
    Avatar    string    `json:"avatar"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

// GetProfile godoc
// @Summary      Get user profile
// @Description  Get authenticated user's profile details
// @Tags         Profile
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} ProfileResponse "Profile retrieved successfully"
// @Failure      401 {object} map[string]interface{} "Unauthorized"
// @Router       /profile [get]
func (h *ProfileHandler) GetProfile(c *gin.Context) {
    userID := c.GetUint("user_id")
    
    user, err := h.userRepo.FindByID(userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }
    
    response := ProfileResponse{
        ID:        user.ID,
        Username:  user.Username,
        Email:     user.Email,
        Name:      user.Name,
        Bio:       user.Bio,
        Age:       user.Age,
        City:      user.City,
        Country:   user.Country,
        Work:      user.Work,
        Avatar:    user.Avatar,
        CreatedAt: user.CreatedAt,
        UpdatedAt: user.UpdatedAt,
    }
    
    c.JSON(http.StatusOK, response)
}

// UpdateProfile godoc
// @Summary      Update user profile
// @Description  Update authenticated user's profile details
// @Tags         Profile
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body UpdateProfileRequest true "Profile update details"
// @Success      200 {object} ProfileResponse "Profile updated successfully"
// @Failure      400 {object} map[string]interface{} "Bad request"
// @Failure      401 {object} map[string]interface{} "Unauthorized"
// @Router       /profile [put]
func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
    userID := c.GetUint("user_id")
    
    var req UpdateProfileRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    user, err := h.userRepo.FindByID(userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }
    
    // Update fields if provided
    if req.Name != "" {
        user.Name = req.Name
    }
    if req.Bio != "" {
        user.Bio = req.Bio
    }
    if req.Age > 0 {
        user.Age = req.Age
    }
    if req.City != "" {
        user.City = req.City
    }
    if req.Country != "" {
        user.Country = req.Country
    }
    if req.Work != "" {
        user.Work = req.Work
    }
    if req.Avatar != "" {
        user.Avatar = req.Avatar
    }
    
    if err := h.userRepo.Update(user); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
        return
    }
    
    // Log activity
    metadata, _ := json.Marshal(req)
    h.activityRepo.Create(&models.Activity{
        UserID:      userID,
        Type:        models.ActivityUpdateProfile,
        Description: "Updated profile information",
        Metadata:    string(metadata),
    })
    
    response := ProfileResponse{
        ID:        user.ID,
        Username:  user.Username,
        Email:     user.Email,
        Name:      user.Name,
        Bio:       user.Bio,
        Age:       user.Age,
        City:      user.City,
        Country:   user.Country,
        Work:      user.Work,
        Avatar:    user.Avatar,
        CreatedAt: user.CreatedAt,
        UpdatedAt: user.UpdatedAt,
    }
    
    c.JSON(http.StatusOK, response)
}