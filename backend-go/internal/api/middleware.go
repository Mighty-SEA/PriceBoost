package api

import (
	"fmt"
	"net/http"
	"strings"

	"priceboost-backend/internal/db"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware extracts JWT token from Authorization header and sets user details in context
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		var tokenString string

		if authHeader != "" {
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Format token tidak valid. Gunakan 'Bearer <token>'."})
				c.Abort()
				return
			}
			tokenString = parts[1]
		} else {
			// Fallback to query parameter token for file download actions
			tokenString = c.Query("token")
		}

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Header Otorisasi (Authorization) atau parameter token diperlukan."})
			c.Abort()
			return
		}

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			// Validate signing method
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return jwtSecretKey, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid atau telah kedaluwarsa."})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak dapat diproses."})
			c.Abort()
			return
		}

		// Read claims and set context keys
		var userID uint
		if val, exists := claims["user_id"]; exists {
			if floatVal, ok := val.(float64); ok {
				userID = uint(floatVal)
			}
		}

		// Verify that the user still exists in the database and fetch latest role/username
		var dbUser db.User
		if err := db.DB.Select("username, role").Where("id = ?", userID).First(&dbUser).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Pengguna tidak terdaftar atau telah dinonaktifkan."})
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Set("username", dbUser.Username)
		c.Set("role", dbUser.Role)

		c.Next()
	}
}

// RequireRole restricts route access based on allowed user roles
func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Informasi peran pengguna tidak ditemukan."})
			c.Abort()
			return
		}

		userRole, ok := role.(string)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{"error": "Peran pengguna tidak valid."})
			c.Abort()
			return
		}

		// Check if userRole is allowed
		allowed := false
		for _, allowedRole := range allowedRoles {
			if userRole == allowedRole {
				allowed = true
				break
			}
		}

		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{"error": "Anda tidak memiliki hak akses (role) untuk melakukan aksi ini."})
			c.Abort()
			return
		}

		c.Next()
	}
}
