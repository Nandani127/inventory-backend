package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// parsePagination reads pageSize and pageNumber from query params.
// Returns (limit, offset, ok). Writes error response and returns ok=false on failure.
func parsePagination(c *gin.Context) (int32, int32, bool) {
	psStr := c.DefaultQuery("pageSize", "20")
	pnStr := c.DefaultQuery("pageNumber", "1")

	ps, err := strconv.ParseInt(psStr, 10, 32)
	if err != nil || ps <= 0 || ps > 200 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pageSize must be between 1 and 200"})
		return 0, 0, false
	}
	pn, err := strconv.ParseInt(pnStr, 10, 32)
	if err != nil || pn <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pageNumber must be >= 1"})
		return 0, 0, false
	}
	return int32(ps), int32((pn - 1) * ps), true
}

// parseID reads a named URL param as int32.
func parseID(c *gin.Context, param string) (int32, bool) {
	id, err := strconv.ParseInt(c.Param(param), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + param})
		return 0, false
	}
	return int32(id), true
}

// parseInt32Query parses a named query string param as *int32. Returns nil if absent.
func parseInt32Query(c *gin.Context, key string) (int32, bool) {
	v := c.Query(key)
	if v == "" {
		return 0, true
	}
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + key})
		return 0, false
	}
	id := int32(n)
	return id, true
}

func pageNumber(offset, limit int32) int32 {
	if limit == 0 {
		return 1
	}
	return offset/limit + 1
}
