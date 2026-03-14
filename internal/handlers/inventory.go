package handlers

import (
	"errors"
	"gk-decor/internal/store"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type adjustInventoryReq struct {
	Barcode      string         `json:"barcode" binding:"required"`
	FromGodownID *int32         `json:"fromGodownId"`
	ToGodownID   *int32         `json:"toGodownId"`
	MovementType string         `json:"movement_type" binding:"required"`
	LengthDelta  pgtype.Numeric `json:"length_delta" binding:"required"`
	Remarks      *string        `json:"remarks"`
	TransferType *string        `json:"transferType"`
	CompletedBy  *string        `json:"completedBy"`
	PerformedBy  int32          `json:"performed_by" binding:"required"`
}

func AdjustInventoryByScan(pool *pgxpool.Pool, queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req adjustInventoryReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx := c.Request.Context()
		tx, err := pool.Begin(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer tx.Rollback(ctx)

		qtx := queries.WithTx(tx)

		switch req.MovementType {
		case "IN":
			_, err = qtx.IncreaseInventoryByBarcode(ctx, store.IncreaseInventoryByBarcodeParams{
				Barcode:     req.Barcode,
				GodownID:    *req.ToGodownID,
				StockLength: req.LengthDelta,
				CreatedBy:   &req.PerformedBy,
			})

		case "OUT":
			_, err = qtx.DecreaseInventoryByBarcode(ctx, store.DecreaseInventoryByBarcodeParams{
				Barcode:     req.Barcode,
				GodownID:    *req.FromGodownID, // ✅ FIX
				StockLength: req.LengthDelta,
				UpdatedBy:   &req.PerformedBy,
			})

		case "TRANSFER":
			if *req.FromGodownID == *req.ToGodownID {
				c.JSON(http.StatusBadRequest, gin.H{"error": "transfer operation in same godown"})
				return
			}

			_, err = qtx.DecreaseInventoryByBarcode(ctx, store.DecreaseInventoryByBarcodeParams{
				Barcode:     req.Barcode,
				GodownID:    *req.FromGodownID,
				StockLength: req.LengthDelta,
				UpdatedBy:   &req.PerformedBy,
			})
			if err == nil {
				_, err = qtx.IncreaseInventoryByBarcode(ctx, store.IncreaseInventoryByBarcodeParams{
					Barcode:     req.Barcode,
					GodownID:    *req.ToGodownID,
					StockLength: req.LengthDelta,
					CreatedBy:   &req.PerformedBy,
				})
			}
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid movement_type"})
			return
		}
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "product not found for barcode"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		_, err = qtx.CreateInventoryMovement(ctx, store.CreateInventoryMovementParams{
			ScannedCode:  req.Barcode,
			FromGodownID: req.FromGodownID,
			ToGodownID:   req.ToGodownID,
			MovementType: req.MovementType,
			LengthDelta:  req.LengthDelta,
			Remarks:      req.Remarks,
			CreatedBy:    &req.PerformedBy,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if err := tx.Commit(ctx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Inventory updated successfully"})
	}
}

func ListGodownInventory(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		godownID, err := strconv.ParseInt(c.Param("godown_id"), 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid godown_id"})
			return
		}

		items, err := queries.ListGodownInventory(c.Request.Context(), int32(godownID))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)
		res := make([]map[string]interface{}, 0, len(items))
		for _, item := range items {
			res = append(res, map[string]interface{}{
				"inventory_id": item.ID,
				"godown_id":    item.GodownID,
				"godown_name":  item.GodownName,
				"product_id":   item.ProductID,
				"product_name": item.ProductName,
				"color_code":   item.ColorCode,
				"barcode":      item.Barcode,
				"length":       item.StandardLength,
				"stock_length": item.StockLength,
				"last_updated": item.UpdatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
			})
		}

		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

func ListProductInventory(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		productID, err := strconv.ParseInt(c.Param("product_id"), 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product_id"})
			return
		}

		items, err := queries.ListProductInventory(c.Request.Context(), int32(productID))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)
		res := make([]map[string]interface{}, 0, len(items))
		for _, item := range items {
			res = append(res, map[string]interface{}{
				"inventory_id": item.ID,
				"godown_id":    item.GodownID,
				"godown_name":  item.GodownName,
				"product_id":   item.ProductID,
				"product_name": item.ProductName,
				"color_code":   item.ColorCode,
				"barcode":      item.Barcode,
				"length":       item.StandardLength,
				"stock_length": item.StockLength,
				"last_updated": item.UpdatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
			})
		}

		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

func ListProductNameInventory(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		productName := c.Param("product_name")
		if productName == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product_name"})
			return
		}

		items, err := queries.ListProductInventoryByProductName(c.Request.Context(), productName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)
		res := make([]map[string]interface{}, 0, len(items))
		for _, item := range items {
			res = append(res, map[string]interface{}{
				"inventory_id": item.ID,
				"godown_id":    item.GodownID,
				"godown_name":  item.GodownName,
				"product_id":   item.ProductID,
				"product_name": item.ProductName,
				"color_code":   item.ColorCode,
				"barcode":      item.Barcode,
				"length":       item.StandardLength,
				"stock_length": item.StockLength,
				"last_updated": item.UpdatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
			})
		}

		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}
