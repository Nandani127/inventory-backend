package handlers

import (
	"errors"
	"gk-decor/internal"
	"gk-decor/internal/store"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
)

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Login(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req loginReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user, err := queries.GetUserByUsername(c.Request.Context(), req.Username)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		decryptedPassword, err := internal.DecryptPassword(user.PasswordHash)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if decryptedPassword != req.Password {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
			return
		}

		signingKey := "DJhtnmW1w3GUGMguf6qj2e0kTwnM1kpcL1BGnsn0S7I="
		if signingKey == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Key is not configured"})
			return
		}

		claims := jwt.MapClaims{
			"sub":      user.ID,
			"username": user.Username,
			"role":     user.Role,
			"iat":      time.Now().Unix(),
			"exp":      time.Now().Add(24 * time.Hour).Unix(),
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signedToken, err := token.SignedString([]byte(signingKey))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		res := map[string]interface{}{
			"id":       user.ID,
			"name":     user.Name,
			"username": user.Username,
			"phone":    user.Phone,
			"salary":   user.Salary,
			"role":     user.Role,
		}

		c.JSON(http.StatusOK, gin.H{
			"token": signedToken,
			"user":  res,
		})
	}
}
