package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"project1/internal/models"
	"project1/internal/repository"
)

// CreateUser handles POST /users
func CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	
	// Bind JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format: " + err.Error()})
		return
	}

	// Validate required fields
	if req.Name == "" || req.DOB == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name and DOB are required"})
		return
	}

	// Parse DOB string to time.Time
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	// Insert user into database
	result, err := repository.DB.Exec(
		"INSERT INTO users (name, dob) VALUES (?, ?)",
		req.Name, dob.Format("2006-01-02"),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user: " + err.Error()})
		return
	}

	// Get the inserted ID
	id, err := result.LastInsertId()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user ID"})
		return
	}

	// Return response
	response := models.UserResponse{
		ID:   int(id),
		Name: req.Name,
		DOB:  req.DOB,
	}
	
	c.JSON(http.StatusCreated, response)
}


	// GetUserByID handles GET /users/:id
func GetUserByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Query user from database
	var user models.User
	var dobStr string
	
	err = repository.DB.QueryRow(
		"SELECT id, name, dob FROM users WHERE id = ?", id,
	).Scan(&user.ID, &user.Name, &dobStr)
	
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Parse DOB string to time.Time
	user.DOB, err = time.Parse("2006-01-02", dobStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid date in database"})
		return
	}

	// Calculate age and create response
	response := models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  dobStr,
		Age:  user.CalculateAge(),
	}
	
	c.JSON(http.StatusOK, response)
}
// UpdateUser handles PUT /users/:id
func UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	// Validate DOB format
	_, err = time.Parse("2006-01-02", req.DOB)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	// Update user in database
	_, err = repository.DB.Exec(
		"UPDATE users SET name = ?, dob = ? WHERE id = ?",
		req.Name, req.DOB, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	// Return response
	response := models.UserResponse{
		ID:   id,
		Name: req.Name,
		DOB:  req.DOB,
	}
	
	c.JSON(http.StatusOK, response)
}

// DeleteUser handles DELETE /users/:id
func DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Delete user from database
	_, err = repository.DB.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
		return
	}

	c.Status(http.StatusNoContent)
}

// ListUsers handles GET /users
func ListUsers(c *gin.Context) {
	// Query all users from database
	rows, err := repository.DB.Query("SELECT id, name, dob FROM users")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}
	defer rows.Close()

	var users []models.UserResponse
	for rows.Next() {
		var user models.User
		var dobStr string
		
		err := rows.Scan(&user.ID, &user.Name, &dobStr)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read user data"})
			return
		}

		// Parse DOB and calculate age
		dob, _ := time.Parse("2006-01-02", dobStr)
		user.DOB = dob
		
		users = append(users, models.UserResponse{
			ID:   user.ID,
			Name: user.Name,
			DOB:  dobStr,
			Age:  user.CalculateAge(),
		})
	}

	c.JSON(http.StatusOK, users)
}