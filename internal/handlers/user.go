package handlers

import (
	"gk-decor/internal"
	"gk-decor/internal/middleware"
	"gk-decor/internal/store"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

type createUserReq struct {
	Name     string         `json:"name" binding:"required"`
	Username string         `json:"username" binding:"required"`
	Phone    string         `json:"phone"`
	Doj      time.Time      `json:"doj"`
	Password string         `json:"password" binding:"required"`
	Salary   pgtype.Numeric `json:"salary"`
	Role     string         `json:"role"` // only honoured when caller is admin
}

func CreateUser(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createUserReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		exists, err := queries.CheckUserExists(c.Request.Context(), req.Username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if exists {
			c.JSON(http.StatusConflict, gin.H{"error": "username already taken"})
			return
		}

		hashed, err := internal.EncryptPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not hash password"})
			return
		}

		// Only admins can create admin accounts
		role := "user"
		if req.Role == "admin" && middleware.GetRole(c) == "admin" {
			role = "admin"
		}

		doj := pgtype.Date{}
		if !req.Doj.IsZero() {
			doj = pgtype.Date{Time: req.Doj, Valid: true}
		}

		user, err := queries.CreateUser(c.Request.Context(), store.CreateUserParams{
			Name:         &req.Name,
			Username:     req.Username,
			Phone:        &req.Phone,
			Doj:          doj,
			Salary:       req.Salary,
			PasswordHash: hashed,
			Role:         role,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"data": gin.H{
			"id":         user.ID,
			"name":       user.Name,
			"username":   user.Username,
			"phone":      user.Phone,
			"salary":     user.Salary,
			"role":       user.Role,
			"created_at": internal.FormatTime(user.CreatedAt),
		}})
	}
}

func GetUsersExceptAdmin(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, offset, ok := parsePagination(c)
		if !ok {
			return
		}

		users, err := queries.GetUsersExceptAdmin(c.Request.Context(), store.GetUsersExceptAdminParams{
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		res := make([]gin.H, 0, len(users))
		for _, u := range users {
			res = append(res, gin.H{
				"id":         u.ID,
				"name":       u.Name,
				"username":   u.Username,
				"phone":      u.Phone,
				"salary":     u.Salary,
				"role":       u.Role,
				"created_at": internal.FormatTime(u.CreatedAt),
			})
		}

		total := int64(0)
		if len(users) > 0 {
			total = users[0].TotalCount
		}

		c.JSON(http.StatusOK, gin.H{
			"data":       res,
			"pagination": paginationMeta(limit, offset, total),
		})

	}
}
