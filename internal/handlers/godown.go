package handlers

import (
	"errors"
	"gk-decor/internal"
	"gk-decor/internal/store"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type createGodownReq struct {
	Name     string  `json:"name"     binding:"required"`
	Location *string `json:"location"`
}

type updateGodownReq struct {
	Name     string  `json:"name"     binding:"required"`
	Location *string `json:"location"`
}

func CreateGodown(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createGodownReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		g, err := queries.CreateGodown(c.Request.Context(), store.CreateGodownParams{
			Name:     req.Name,
			Location: req.Location,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"data": formatGodown(g)})
	}
}

func ListGodowns(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		godowns, err := queries.ListGodowns(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		res := make([]gin.H, 0, len(godowns))
		for _, g := range godowns {
			res = append(res, formatGodown(g))
		}
		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

func BriefGodownList(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		list, err := queries.BriefGodownList(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": list})
	}
}

func UpdateGodown(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		var req updateGodownReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		g, err := queries.UpdateGodown(c.Request.Context(), store.UpdateGodownParams{
			ID:       id,
			Name:     req.Name,
			Location: req.Location,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "godown not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": formatGodown(g)})
	}
}

func DeleteGodown(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		rows, err := queries.DeleteGodown(c.Request.Context(), id)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				c.JSON(http.StatusConflict, gin.H{"error": "cannot delete godown that has inventory or movements"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if rows == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "godown not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "godown deleted"})
	}
}

func formatGodown(g store.Godown) gin.H {
	return gin.H{
		"id":         g.ID,
		"name":       g.Name,
		"location":   g.Location,
		"created_at": internal.FormatTime(g.CreatedAt),
		"updated_at": internal.FormatTime(g.UpdatedAt),
	}
}
