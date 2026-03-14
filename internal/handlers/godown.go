package handlers

import (
	"errors"
	"gk-decor/internal/store"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type createGodownReq struct {
	Name     string  `json:"name" binding:"required"`
	Location *string `json:"location"`
}

type updateGodownReq struct {
	Name     string  `json:"name" binding:"required"`
	Location *string `json:"location"`
}

func CreateGodown(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createGodownReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		godown, err := queries.CreateGodown(c.Request.Context(), store.CreateGodownParams{
			Name:     req.Name,
			Location: req.Location,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)
		res := map[string]interface{}{
			"id":         godown.ID,
			"name":       godown.Name,
			"location":   godown.Location,
			"created_at": godown.CreatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
		}

		c.JSON(http.StatusCreated, gin.H{"data": res})
	}
}

func ListGodowns(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		godowns, err := queries.ListGodowns(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)
		res := make([]map[string]interface{}, 0, len(godowns))
		for _, godown := range godowns {
			res = append(res, map[string]interface{}{
				"id":         godown.ID,
				"name":       godown.Name,
				"location":   godown.Location,
				"created_at": godown.CreatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
				"updated_at": godown.UpdatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
			})
		}

		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

func UpdateGodown(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid godown id"})
			return
		}

		var req updateGodownReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		godown, err := queries.UpdateGodown(c.Request.Context(), store.UpdateGodownParams{
			ID:       int32(id),
			Name:     req.Name,
			Location: req.Location,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "Godown not found"})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)
		res := map[string]interface{}{
			"id":         godown.ID,
			"name":       godown.Name,
			"location":   godown.Location,
			"updated_at": godown.UpdatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
		}

		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

func DeleteGodown(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid godown id"})
			return
		}

		rowsAffected, err := queries.DeleteGodown(c.Request.Context(), int32(id))
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				c.JSON(http.StatusConflict, gin.H{"error": "Cannot delete godown with inventory or movements"})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Godown not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Godown deleted successfully"})
	}
}

func BriefGodownList(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		list, err := queries.BriefGodownList(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Can not fetch godown list"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": list})
	}
}
