package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"todo-app/internal/database"
	"todo-app/internal/models"
	"todo-app/internal/repository"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	todoRepo     *repository.TodoRepository
	activityRepo *repository.ActivityRepository
}

func NewTodoHandler() *TodoHandler {
	return &TodoHandler{
		todoRepo:     repository.NewTodoRepository(database.DB),
		activityRepo: repository.NewActivityRepository(database.DB),
	}
}

type CreateTodoRequest struct {
	Title       string `json:"title" binding:"required" example:"Buy groceries" description:"Todo title"`
	Description string `json:"description" example:"Buy milk, eggs, and bread" description:"Todo description"`
	Status      string `json:"status" example:"todo" enums:"todo,doing,done" description:"Todo status"`
}

type UpdateTodoRequest struct {
	Title       string `json:"title" example:"Buy groceries" description:"Updated title"`
	Description string `json:"description" example:"Buy milk, eggs, and bread" description:"Updated description"`
	Status      string `json:"status" example:"doing" enums:"todo,doing,done" description:"Updated status"`
}

// CreateTodo godoc
// @Summary      Create a new todo
// @Description  Create a todo item for the authenticated user. Status can be: todo, doing, or done.
// @Tags         Todos
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body CreateTodoRequest true "Todo details"
// @Success      201 {object} models.Todo "Todo created successfully"
// @Failure      400 {object} map[string]interface{} "Bad request - Invalid input"
// @Failure      401 {object} map[string]interface{} "Unauthorized - Invalid or missing token"
// @Failure      500 {object} map[string]interface{} "Internal server error"
// @Router       /todos [post]
func (h *TodoHandler) CreateTodo(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req CreateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := models.TodoStatus(req.Status)
	if status == "" {
		status = models.StatusTodo
	}

	todo := &models.Todo{
		Title:       req.Title,
		Description: req.Description,
		Status:      status,
		UserID:      userID,
	}

	if err := h.todoRepo.Create(todo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create todo"})
		return
	}

	// Track activity
	metadata, _ := json.Marshal(map[string]interface{}{
		"todo_id": todo.ID,
		"title":   todo.Title,
	})
	h.activityRepo.Create(&models.Activity{
		UserID:      userID,
		Type:        models.ActivityCreateTodo,
		Description: "Created new todo: " + todo.Title,
		Metadata:    string(metadata),
	})

	c.JSON(http.StatusCreated, todo)
}

// GetAllTodos godoc
// @Summary      Get all todos
// @Description  Retrieve all todo items for the authenticated user, ordered by creation date
// @Tags         Todos
// @Produce      json
// @Security     BearerAuth
// @Success      200 {array} models.Todo "List of todos retrieved successfully"
// @Failure      401 {object} map[string]interface{} "Unauthorized - Invalid or missing token"
// @Failure      500 {object} map[string]interface{} "Internal server error"
// @Router       /todos [get]
func (h *TodoHandler) GetAllTodos(c *gin.Context) {
	userID := c.GetUint("user_id")

	todos, err := h.todoRepo.GetAllByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch todos"})
		return
	}

	c.JSON(http.StatusOK, todos)
}

// GetTodoByID godoc
// @Summary      Get a todo by ID
// @Description  Retrieve a specific todo item by its ID for the authenticated user
// @Tags         Todos
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "Todo ID"
// @Success      200 {object} models.Todo "Todo retrieved successfully"
// @Failure      400 {object} map[string]interface{} "Bad request - Invalid ID"
// @Failure      401 {object} map[string]interface{} "Unauthorized - Invalid or missing token"
// @Failure      404 {object} map[string]interface{} "Not found - Todo doesn't exist"
// @Router       /todos/{id} [get]
func (h *TodoHandler) GetTodoByID(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
		return
	}

	todo, err := h.todoRepo.GetByIDAndUserID(uint(id), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	c.JSON(http.StatusOK, todo)
}

// UpdateTodo godoc
// @Summary      Update a todo
// @Description  Update an existing todo item's title, description, or status
// @Tags         Todos
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "Todo ID"
// @Param        request body UpdateTodoRequest true "Updated todo details"
// @Success      200 {object} models.Todo "Todo updated successfully"
// @Failure      400 {object} map[string]interface{} "Bad request - Invalid input"
// @Failure      401 {object} map[string]interface{} "Unauthorized - Invalid or missing token"
// @Failure      404 {object} map[string]interface{} "Not found - Todo doesn't exist"
// @Failure      500 {object} map[string]interface{} "Internal server error"
// @Router       /todos/{id} [put]
func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
		return
	}

	todo, err := h.todoRepo.GetByIDAndUserID(uint(id), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	var req UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	oldStatus := todo.Status

	if req.Title != "" {
		todo.Title = req.Title
	}
	if req.Description != "" {
		todo.Description = req.Description
	}
	if req.Status != "" {
		todo.Status = models.TodoStatus(req.Status)
	}

	if err := h.todoRepo.Update(todo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update todo"})
		return
	}

	// Track activity based on changes
	if oldStatus != todo.Status && todo.Status == models.StatusDone {
		metadata, _ := json.Marshal(map[string]interface{}{
			"todo_id": todo.ID,
			"title":   todo.Title,
		})
		h.activityRepo.Create(&models.Activity{
			UserID:      userID,
			Type:        models.ActivityCompleteTodo,
			Description: "Completed todo: " + todo.Title,
			Metadata:    string(metadata),
		})
	} else {
		metadata, _ := json.Marshal(map[string]interface{}{
			"todo_id": todo.ID,
			"title":   todo.Title,
		})
		h.activityRepo.Create(&models.Activity{
			UserID:      userID,
			Type:        models.ActivityUpdateTodo,
			Description: "Updated todo: " + todo.Title,
			Metadata:    string(metadata),
		})
	}

	c.JSON(http.StatusOK, todo)
}

// DeleteTodo godoc
// @Summary      Delete a todo
// @Description  Delete a todo item permanently
// @Tags         Todos
// @Security     BearerAuth
// @Param        id path int true "Todo ID"
// @Success      200 {object} map[string]interface{} "Todo deleted successfully"
// @Failure      400 {object} map[string]interface{} "Bad request - Invalid ID"
// @Failure      401 {object} map[string]interface{} "Unauthorized - Invalid or missing token"
// @Failure      404 {object} map[string]interface{} "Not found - Todo doesn't exist"
// @Router       /todos/{id} [delete]
func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
		return
	}

	todo, err := h.todoRepo.GetByIDAndUserID(uint(id), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	if err := h.todoRepo.Delete(uint(id), userID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	// Track activity
	metadata, _ := json.Marshal(map[string]interface{}{
		"todo_id": todo.ID,
		"title":   todo.Title,
	})
	h.activityRepo.Create(&models.Activity{
		UserID:      userID,
		Type:        models.ActivityDeleteTodo,
		Description: "Deleted todo: " + todo.Title,
		Metadata:    string(metadata),
	})

	c.JSON(http.StatusOK, gin.H{"message": "Todo deleted successfully"})
}
