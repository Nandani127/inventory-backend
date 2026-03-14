package handlers

import (
	"gk-decor/internal"
	"gk-decor/internal/store"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

type createUserReq struct {
	Name     string         `json:"name"`
	Username string         `json:"username"`
	Phone    string         `json:"phone"`
	Doj      time.Time      `json:"doj"`
	Password string         `json:"password"`
	Salary   pgtype.Numeric `json:"salary"`
}

func CreateUser(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {

		// user, err := middlewares.GetUserFromContext(c)
		// if err != nil {
		// 	helper.SendUnauthorized(c, err.Error())
		// 	return
		// }

		var req createUserReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		userCount, err := queries.CheckUserExists(c.Request.Context(), req.Username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if userCount {
			c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
			return
		}

		// Hash the password
		hashedPassword, err := internal.EncryptPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		user, err := queries.CreateUser(c.Request.Context(), store.CreateUserParams{
			Name:         &req.Name,
			Username:     req.Username,
			Phone:        &req.Phone,
			PasswordHash: hashedPassword,
			Role:         "user",
			Salary:       req.Salary,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)

		res := map[string]interface{}{
			"id":         user.ID,
			"name":       user.Name,
			"username":   user.Username,
			"phone":      user.Phone,
			"salary":     user.Salary,
			"created_at": user.CreatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
		}

		// helper.SendCreated(c, userData, "User created successfully")
		c.JSON(http.StatusCreated, gin.H{"data": res})
	}
}

func GetUsersExceptAdmin(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		users, err := queries.GetUsersExceptAdmin(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)

		res := make([]map[string]interface{}, 0, len(users))
		for _, user := range users {
			res = append(res, map[string]interface{}{
				"id":         user.ID,
				"name":       user.Name,
				"username":   user.Username,
				"phone":      user.Phone,
				"salary":     user.Salary,
				"role":       user.Role,
				"created_at": user.CreatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
			})
		}

		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}
