package api

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"priceboost-backend/internal/db"
	"priceboost-backend/internal/logger"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// JWT Secret Key
var jwtSecretKey = []byte(getEnv("JWT_SECRET", "priceboost_super_secret_jwt_key_2026_98765"))

// getEnv gets an environment variable or falls back to a default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// GenerateJWT generates a JWT token for a given user
func GenerateJWT(user *db.User) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"role":     user.Role,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecretKey)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

// LoginRequest represents login credentials payload
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginHandler handles user authentication and issues a JWT token
func LoginHandler(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username dan password wajib diisi."})
		return
	}

	var user db.User
	if err := db.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau password salah."})
		return
	}

	// Compare passwords
	err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau password salah."})
		return
	}

	// Generate JWT Token
	token, err := GenerateJWT(&user)
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to generate JWT token: %v", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat sesi login."})
		return
	}

	logger.Info(fmt.Sprintf("User '%s' logged in successfully with role '%s'", user.Username, user.Role))
	c.JSON(http.StatusOK, gin.H{
		"token":    token,
		"username": user.Username,
		"role":     user.Role,
	})
}

// UserCRUDRequest represents payload for creating or updating a user
type UserCRUDRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password"` // Optional on update
	Role     string `json:"role" binding:"required"`
}

// ListUsersHandler returns list of users based on caller's role permissions
func ListUsersHandler(c *gin.Context) {
	callerRole := c.GetString("role")

	var users []db.User
	var err error

	if callerRole == "super_admin" {
		// Super Admin can see all users
		err = db.DB.Order("id asc").Find(&users).Error
	} else if callerRole == "admin" {
		// Admin can only see users with role 'user'
		err = db.DB.Where("role = ?", "user").Order("id asc").Find(&users).Error
	} else {
		c.JSON(http.StatusForbidden, gin.H{"error": "Anda tidak memiliki izin untuk melihat daftar user."})
		return
	}

	if err != nil {
		logger.Error(fmt.Sprintf("Failed to list users: %v", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar user."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": users})
}

// CreateUserHandler creates a new user, restricting role assignments based on caller role
func CreateUserHandler(c *gin.Context) {
	callerRole := c.GetString("role")

	var req UserCRUDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password wajib diisi untuk pengguna baru."})
		return
	}

	// RBAC validations
	if callerRole == "admin" && req.Role != "user" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin hanya diperbolehkan membuat pengguna biasa (role: user)."})
		return
	}
	if req.Role == "super_admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Tidak diizinkan membuat pengguna dengan role Super Admin."})
		return
	}
	if req.Role != "admin" && req.Role != "user" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Role tidak valid. Gunakan 'admin' atau 'user'."})
		return
	}

	// Check if username already exists
	var count int64
	db.DB.Model(&db.User{}).Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username sudah terdaftar."})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengenkripsi password."})
		return
	}

	newUser := db.User{
		Username:     req.Username,
		PasswordHash: string(hashedPassword),
		Role:         req.Role,
	}

	if err := db.DB.Create(&newUser).Error; err != nil {
		logger.Error(fmt.Sprintf("Failed to create user: %v", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan user baru ke database."})
		return
	}

	logger.Info(fmt.Sprintf("New user '%s' created with role '%s' by caller role '%s'", newUser.Username, newUser.Role, callerRole))
	c.JSON(http.StatusCreated, gin.H{"message": "User berhasil dibuat.", "data": newUser})
}

// UpdateUserHandler updates user details, enforcing role-based limits
func UpdateUserHandler(c *gin.Context) {
	callerRole := c.GetString("role")
	callerID := c.GetUint("user_id")
	targetIDStr := c.Param("id")

	targetID, err := strconv.ParseUint(targetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID user tidak valid."})
		return
	}

	var targetUser db.User
	if err := db.DB.First(&targetUser, targetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User tidak ditemukan."})
		return
	}

	var req UserCRUDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// RBAC validations
	if callerRole == "admin" {
		if targetUser.Role != "user" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin hanya dapat memperbarui data pengguna biasa (role: user)."})
			return
		}
		if req.Role != "user" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin tidak dapat mengubah role pengguna menjadi Admin/Super Admin."})
			return
		}
	}

	if targetUser.Role == "super_admin" && uint(targetID) != callerID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Data Super Admin lain tidak dapat diubah."})
		return
	}

	if req.Role == "super_admin" && targetUser.Role != "super_admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Tidak dapat mengubah role pengguna menjadi Super Admin."})
		return
	}

	// Check username conflict
	if req.Username != targetUser.Username {
		var count int64
		db.DB.Model(&db.User{}).Where("username = ? AND id != ?", req.Username, targetID).Count(&count)
		if count > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Username sudah digunakan oleh user lain."})
			return
		}
		targetUser.Username = req.Username
	}

	// Update password if provided
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengenkripsi password."})
			return
		}
		targetUser.PasswordHash = string(hashedPassword)
	}

	targetUser.Role = req.Role
	targetUser.UpdatedAt = time.Now()

	if err := db.DB.Save(&targetUser).Error; err != nil {
		logger.Error(fmt.Sprintf("Failed to update user: %v", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data user."})
		return
	}

	logger.Info(fmt.Sprintf("User '%s' (ID %d) updated by caller role '%s'", targetUser.Username, targetID, callerRole))
	c.JSON(http.StatusOK, gin.H{"message": "User berhasil diperbarui.", "data": targetUser})
}

// DeleteUserHandler deletes a user based on RBAC rules
func DeleteUserHandler(c *gin.Context) {
	callerRole := c.GetString("role")
	callerID := c.GetUint("user_id")
	targetIDStr := c.Param("id")

	targetID, err := strconv.ParseUint(targetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID user tidak valid."})
		return
	}

	var targetUser db.User
	if err := db.DB.First(&targetUser, targetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User tidak ditemukan."})
		return
	}

	// RBAC validations
	if callerRole == "admin" && targetUser.Role != "user" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin hanya dapat menghapus pengguna biasa (role: user)."})
		return
	}

	if targetUser.Role == "super_admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Akun Super Admin utama tidak dapat dihapus."})
		return
	}

	if uint(targetID) == callerID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Anda tidak dapat menghapus akun Anda sendiri saat sedang aktif login."})
		return
	}

	if err := db.DB.Delete(&targetUser).Error; err != nil {
		logger.Error(fmt.Sprintf("Failed to delete user: %v", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus user dari database."})
		return
	}

	logger.Info(fmt.Sprintf("User '%s' (ID %d) deleted by caller role '%s'", targetUser.Username, targetID, callerRole))
	c.JSON(http.StatusOK, gin.H{"message": "User berhasil dihapus."})
}
