package handlers

import (
	"errors"
	"gk-decor/internal"
	"gk-decor/internal/middleware"
	"gk-decor/internal/store"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ── Add roll (with optional initial stock) ────────────────────────────────────

type addRollReq struct {
	ProductID      int32          `json:"productId"      binding:"required"`
	StandardLength pgtype.Numeric `json:"standardLength" binding:"required"`
	Price          pgtype.Numeric `json:"price"`
	Quantity       int32          `json:"quantity"`
	GodownID       int32          `json:"godownId"`
	Remarks        *string        `json:"remarks"`
}

func AddRoll(pool *pgxpool.Pool, queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req addRollReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		quantity := req.Quantity
		if quantity <= 0 {
			quantity = 1
		}

		callerID := middleware.GetUserID(c)
		ctx := c.Request.Context()

		remarks := ""
		if req.Remarks != nil {
			remarks = *req.Remarks
		}
		transitTrue := true

		tx, err := pool.Begin(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer tx.Rollback(ctx)
		qtx := queries.WithTx(tx)

		created := make([]gin.H, 0, quantity)
		for i := int32(0); i < quantity; i++ {
			barcode, err := internal.GenerateUniqueRollBarcode(req.ProductID, req.StandardLength)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate barcode"})
				return
			}

			roll, err := qtx.AddProductRoll(ctx, store.AddProductRollParams{
				ProductID:      req.ProductID,
				StandardLength: req.StandardLength,
				Price:          req.Price,
				Barcode:        barcode,
				CreatedBy:      &callerID,
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			_, err = qtx.IncreaseInventory(ctx, store.IncreaseInventoryParams{
				GodownID:    req.GodownID,
				RollID:      roll.ID,
				TotalLength: req.StandardLength,
				CreatedBy:   &callerID,
				UpdatedBy:   &callerID,
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			_, err = qtx.CreateMovement(ctx, store.CreateMovementParams{
				RollID:          roll.ID,
				FromGodownID:    nil,
				ToGodownID:      &req.GodownID,
				MovementType:    "IN",
				LengthDelta:     req.StandardLength,
				ScannedCode:     barcode,
				TransitComplete: &transitTrue,
				Remarks:         &remarks,
				CreatedBy:       &callerID,
				CompletedBy:     &callerID,
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			created = append(created, gin.H{
				"id":         roll.ID,
				"barcode":    roll.Barcode,
				"created_at": internal.FormatTime(roll.CreatedAt),
			})
		}

		if err := tx.Commit(ctx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		data := map[string]interface{}{
			"productId":      req.ProductID,
			"standardLength": req.StandardLength,
			"price":          req.Price,
			"barcodes":       created,
		}

		c.JSON(http.StatusCreated, gin.H{"data": data})
	}
}

// ── List rolls (paginated) ────────────────────────────────────────────────────

func ListRolls(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, offset, ok := parsePagination(c)
		if !ok {
			return
		}

		rolls, err := queries.ListRolls(c.Request.Context(), store.ListRollsParams{
			Column1: c.Query("name"),
			Limit:   limit,
			Offset:  offset,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		res := make([]gin.H, 0, len(rolls))
		for _, r := range rolls {
			res = append(res, gin.H{
				"id":             r.ID,
				"productId":      r.ProductID,
				"productName":    r.ProductName,
				"colorCode":      r.ColorCode,
				"price":          r.Price,
				"standardLength": r.StandardLength,
				"barcode":        r.Barcode,
				"created_at":     internal.FormatTime(r.CreatedAt),
				"updated_at":     internal.FormatTime(r.UpdatedAt),
			})
		}

		total := int64(0)
		if len(rolls) > 0 {
			total = rolls[0].TotalCount
		}
		c.JSON(http.StatusOK, gin.H{
			"data":       res,
			"pagination": paginationMeta(limit, offset, total),
		})
	}
}

// ── List rolls by product ─────────────────────────────────────────────────────

func ListRollsByProduct(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		productID, ok := parseID(c, "product_id")
		if !ok {
			return
		}
		rolls, err := queries.ListRollsByProduct(c.Request.Context(), productID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		res := make([]gin.H, 0, len(rolls))
		for _, r := range rolls {
			res = append(res, formatRollBasic(r))
		}
		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

// ── Get roll by ID ────────────────────────────────────────────────────────────

func GetRollByID(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		roll, err := queries.GetRollByID(c.Request.Context(), id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "roll not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": formatRollIdDetail(roll)})
	}
}

// ── Get roll by barcode ───────────────────────────────────────────────────────

func GetRollByBarcode(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		barcode := c.Param("barcode")
		if barcode == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "barcode is required"})
			return
		}
		roll, err := queries.GetRollByBarcode(c.Request.Context(), barcode)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "roll not found for barcode"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": formatRollDetail(roll)})
	}
}

func GetRollDetailsByBarcode(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		barcode := c.Param("barcode")
		if barcode == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "barcode is required"})
			return
		}
		roll, err := queries.GetRollDetailsByBarcode(c.Request.Context(), barcode)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "roll not found for barcode"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": roll})
	}
}

// ── Update roll ───────────────────────────────────────────────────────────────

type updateRollReq struct {
	StandardLength pgtype.Numeric `json:"standardLength" binding:"required"`
	Price          pgtype.Numeric `json:"price"`
	UpdatedBy      int32          `json:"updatedBy"`
}

func UpdateRoll(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		var req updateRollReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		callerID := middleware.GetUserID(c)

		// UpdateRoll query: $1=id, $2=standard_length, $3=updated_by, $4=min_stock_length
		roll, err := queries.UpdateRoll(c.Request.Context(), store.UpdateRollParams{
			ID:             id,
			StandardLength: req.StandardLength,
			Price:          req.Price,
			UpdatedBy:      &callerID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "roll not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": gin.H{
			"id":             roll.ID,
			"productId":      roll.ProductID,
			"standardLength": roll.StandardLength,
			"price":          roll.Price,
			"barcode":        roll.Barcode,
			"updated_at":     internal.FormatTime(roll.UpdatedAt),
		}})
	}
}

// ── Delete roll ───────────────────────────────────────────────────────────────

func DeleteRoll(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		callerID := middleware.GetUserID(c)
		if err := queries.SoftDeleteRoll(c.Request.Context(), store.SoftDeleteRollParams{
			ID:        id,
			DeletedBy: &callerID,
		}); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "roll deleted"})
	}
}

// ── Formatters ────────────────────────────────────────────────────────────────

// formatRollBasic formats a ListRollsByProductRow (name + color_code only, no description/price).
func formatRollBasic(r store.ListRollsByProductRow) gin.H {
	return gin.H{
		"id":             r.ID,
		"productId":      r.ProductID,
		"productName":    r.ProductName,
		"colorCode":      r.ColorCode,
		"standardLength": r.StandardLength,
		"price":          r.Price,
		"barcode":        r.Barcode,
		"created_at":     internal.FormatTime(r.CreatedAt),
		"updated_at":     internal.FormatTime(r.UpdatedAt),
	}
}

// formatRollDetail formats a GetRollByBarcodeRow (includes product fields).
func formatRollDetail(r store.GetRollByBarcodeRow) gin.H {
	return gin.H{
		"id":             r.ID,
		"productId":      r.ProductID,
		"productName":    r.ProductName,
		"colorCode":      r.ColorCode,
		"description":    r.Description,
		"price":          r.Price,
		"standardLength": r.StandardLength,
		"barcode":        r.Barcode,
		"created_at":     internal.FormatTime(r.CreatedAt),
		"updated_at":     internal.FormatTime(r.UpdatedAt),
	}
}

// formatRollDetail formats a GetRollByIDRow (includes product fields).
func formatRollIdDetail(r store.GetRollByIDRow) gin.H {
	return gin.H{
		"id":             r.ID,
		"productId":      r.ProductID,
		"productName":    r.ProductName,
		"colorCode":      r.ColorCode,
		"description":    r.Description,
		"price":          r.Price,
		"standardLength": r.StandardLength,
		"barcode":        r.Barcode,
		"created_at":     internal.FormatTime(r.CreatedAt),
		"updated_at":     internal.FormatTime(r.UpdatedAt),
	}
}
