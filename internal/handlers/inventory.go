package handlers

import (
	"errors"
	"fmt"
	"gk-decor/internal"
	"gk-decor/internal/middleware"
	"gk-decor/internal/store"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ── IN / OUT scan ─────────────────────────────────────────────────────────────

type scanReq struct {
	Barcode      string         `json:"barcode"      binding:"required"`
	GodownID     int32          `json:"godownId"     binding:"required"`
	MovementType string         `json:"movementType" binding:"required"`
	LengthDelta  pgtype.Numeric `json:"lengthDelta"  binding:"required"`
	Remarks      *string        `json:"remarks"`
}

func AdjustInventoryByScan(pool *pgxpool.Pool, queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var reqs []scanReq
		if err := c.ShouldBindJSON(&reqs); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if len(reqs) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "request array must not be empty"})
			return
		}

		for i, req := range reqs {
			if !req.LengthDelta.Valid || req.LengthDelta.Int == nil || req.LengthDelta.Int.Sign() <= 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("item[%d]: lengthDelta must be greater than 0", i)})
				return
			}
		}

		ctx := c.Request.Context()
		callerID := middleware.GetUserID(c)

		tx, err := pool.Begin(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer tx.Rollback(ctx)
		qtx := queries.WithTx(tx)

		transitTrue := true
		results := make([]gin.H, 0, len(reqs))

		for i, req := range reqs {
			roll, err := qtx.GetRollByBarcode(ctx, req.Barcode)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("item[%d]: no roll found for barcode %s", i, req.Barcode)})
					return
				}
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			_, err = qtx.DecreaseInventory(ctx, store.DecreaseInventoryParams{
				GodownID:    req.GodownID,
				RollID:      roll.ID,
				TotalLength: req.LengthDelta,
				UpdatedBy:   &callerID,
			})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					c.JSON(http.StatusConflict, gin.H{"error": fmt.Sprintf("item[%d]: insufficient stock for barcode %s in godown %d", i, req.Barcode, req.GodownID)})
					return
				}
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			fromGodown := req.GodownID
			movement, err := qtx.CreateMovement(ctx, store.CreateMovementParams{
				RollID:          roll.ID,
				FromGodownID:    &fromGodown,
				ToGodownID:      nil,
				MovementType:    req.MovementType,
				LengthDelta:     req.LengthDelta,
				ScannedCode:     req.Barcode,
				TransitComplete: &transitTrue,
				Remarks:         req.Remarks,
				CreatedBy:       &callerID,
				CompletedBy:     &callerID,
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			results = append(results, gin.H{
				"movementId":  movement.ID,
				"barcode":     roll.Barcode,
				"productName": roll.ProductName,
				"colorCode":   roll.ColorCode,
				"lengthDelta": req.LengthDelta,
			})
		}

		if err := tx.Commit(ctx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "inventory updated",
			"data":    results,
		})
	}
}

// ── Transfer step 1: initiate ─────────────────────────────────────────────────

type initiateTransferReq struct {
	Barcode      string         `json:"barcode"      binding:"required"`
	FromGodownID int32          `json:"fromGodownId" binding:"required"`
	ToGodownID   int32          `json:"toGodownId"   binding:"required"`
	LengthDelta  pgtype.Numeric `json:"lengthDelta"  binding:"required"`
	Remarks      *string        `json:"remarks"`
}

func InitiateTransfer(pool *pgxpool.Pool, queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var reqs []initiateTransferReq
		if err := c.ShouldBindJSON(&reqs); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if len(reqs) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "request array must not be empty"})
			return
		}

		for i, req := range reqs {
			if !req.LengthDelta.Valid || req.LengthDelta.Int == nil || req.LengthDelta.Int.Sign() <= 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("item[%d]: lengthDelta must be greater than 0", i)})
				return
			}
			if req.FromGodownID == req.ToGodownID {
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("item[%d]: source and destination godown must differ", i)})
				return
			}
		}

		ctx := c.Request.Context()
		callerID := middleware.GetUserID(c)

		tx, err := pool.Begin(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer tx.Rollback(ctx)
		qtx := queries.WithTx(tx)

		results := make([]gin.H, 0, len(reqs))

		for i, req := range reqs {
			roll, err := qtx.GetRollByBarcode(ctx, req.Barcode)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("item[%d]: no roll found for barcode %s", i, req.Barcode)})
					return
				}
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			_, err = qtx.DecreaseInventory(ctx, store.DecreaseInventoryParams{
				GodownID:    req.FromGodownID,
				RollID:      roll.ID,
				TotalLength: req.LengthDelta,
				UpdatedBy:   &callerID,
			})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					c.JSON(http.StatusConflict, gin.H{"error": fmt.Sprintf("item[%d]: insufficient stock for barcode %s in godown %d", i, req.Barcode, req.FromGodownID)})
					return
				}
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			movement, err := qtx.InitiateTransfer(ctx, store.InitiateTransferParams{
				RollID:       roll.ID,
				FromGodownID: &req.FromGodownID,
				ToGodownID:   &req.ToGodownID,
				LengthDelta:  req.LengthDelta,
				ScannedCode:  req.Barcode,
				Remarks:      req.Remarks,
				CreatedBy:    &callerID,
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			results = append(results, gin.H{
				"movementId":      movement.ID,
				"rollId":          movement.RollID,
				"fromGodownId":    movement.FromGodownID,
				"toGodownId":      movement.ToGodownID,
				"lengthDelta":     movement.LengthDelta,
				"transitComplete": movement.TransitComplete,
				"initiated_at":    internal.FormatTime(movement.CreatedAt),
			})
		}

		if err := tx.Commit(ctx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "transfer initiated — items are in transit",
			"data":    results,
		})
	}
}

// ── Transfer step 2: complete ─────────────────────────────────────────────────

type completeTransferReq struct {
	MovementID int32 `json:"movementId" binding:"required"`
}

func CompleteTransfer(pool *pgxpool.Pool, queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req completeTransferReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx := c.Request.Context()
		callerID := middleware.GetUserID(c)

		// Fetch pending movement to get roll + length + godown IDs
		movement, err := queries.GetMovementByID(ctx, req.MovementID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "movement not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if movement.MovementType != "TRANSFER" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "movement is not a TRANSFER"})
			return
		}
		if movement.TransitComplete == nil || *movement.TransitComplete {
			c.JSON(http.StatusConflict, gin.H{"error": "transfer already completed"})
			return
		}
		if movement.ToGodownID == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "transfer has no destination godown"})
			return
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer tx.Rollback(ctx)
		qtx := queries.WithTx(tx)

		// Add stock at destination godown
		_, err = qtx.IncreaseInventory(ctx, store.IncreaseInventoryParams{
			GodownID:    *movement.ToGodownID,
			RollID:      movement.RollID,
			TotalLength: movement.LengthDelta,
			CreatedBy:   &callerID,
			UpdatedBy:   &callerID,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Mark movement complete
		completed, err := qtx.CompleteTransfer(ctx, store.CompleteTransferParams{
			ID:          req.MovementID,
			CompletedBy: &callerID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusConflict, gin.H{"error": "transfer already completed or not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if err := tx.Commit(ctx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":         "transfer completed",
			"movementId":      completed.ID,
			"rollId":          completed.RollID,
			"fromGodownId":    completed.FromGodownID,
			"toGodownId":      completed.ToGodownID,
			"lengthDelta":     completed.LengthDelta,
			"transitComplete": completed.TransitComplete,
			"completed_at":    internal.FormatTime(completed.CompletedOn),
		})
	}
}

// ── In-transit ────────────────────────────────────────────────────────────────

func ListInTransit(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := queries.ListInTransit(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		res := make([]gin.H, 0, len(items))
		for _, item := range items {
			res = append(res, gin.H{
				"movementId":     item.ID,
				"rollId":         item.RollID,
				"barcode":        item.Barcode,
				"standardLength": item.StandardLength,
				"productName":    item.ProductName,
				"colorCode":      item.ColorCode,
				"fromGodownId":   item.FromGodownID,
				"fromGodownName": item.FromGodownName,
				"toGodownId":     item.ToGodownID,
				"toGodownName":   item.ToGodownName,
				"lengthDelta":    item.LengthDelta,
				"remarks":        item.Remarks,
				"initiated_at":   internal.FormatTime(item.CreatedAt),
			})
		}
		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

type godownTransit struct {
	FromGodownID int32 `json:"fromGodownId"`
	ToGodownID   int32 `json:"toGodownId"`
}

func ListInTransitByGodown(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		params := store.ListInTransitByGodownIdsParams{}

		if s := c.Query("fromGodownId"); s != "" {
			v, ok := parseInt32Query(c, "fromGodownId")
			if !ok {
				return
			}
			params.FromGodownID = &v
		}

		if s := c.Query("toGodownId"); s != "" {
			v, ok := parseInt32Query(c, "toGodownId")
			if !ok {
				return
			}
			params.ToGodownID = &v
		}

		if params.FromGodownID == nil && params.ToGodownID == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "at least one of fromGodownId or toGodownId is required"})
			return
		}

		items, err := queries.ListInTransitByGodownIds(c.Request.Context(), params)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		res := make([]gin.H, 0, len(items))
		for _, item := range items {
			res = append(res, gin.H{
				"movementId":     item.ID,
				"rollId":         item.RollID,
				"barcode":        item.Barcode,
				"standardLength": item.StandardLength,
				"productName":    item.ProductName,
				"colorCode":      item.ColorCode,
				"fromGodownId":   item.FromGodownID,
				"fromGodownName": item.FromGodownName,
				"toGodownId":     item.ToGodownID,
				"toGodownName":   item.ToGodownName,
				"lengthDelta":    item.LengthDelta,
				"remarks":        item.Remarks,
				"initiated_at":   internal.FormatTime(item.CreatedAt),
			})
		}
		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

// ── Movement history ──────────────────────────────────────────────────────────

func ListMovementHistory(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, offset, ok := parsePagination(c)
		if !ok {
			return
		}

		params := store.ListMovementHistoryParams{
			Limit:  limit,
			Offset: offset,
		}

		rollBarcode := c.Query("rollBarcode")
		if !ok {
			return
		}
		params.Column1 = rollBarcode

		productID, ok := parseInt32Query(c, "productId")
		if !ok {
			return
		}
		params.Column2 = productID

		godownID, ok := parseInt32Query(c, "godownId")
		if !ok {
			return
		}
		params.Column3 = godownID

		params.Column4 = c.Query("movementType")

		if v := c.Query("fromDate"); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "fromDate must be RFC3339 e.g. 2025-01-01T00:00:00Z"})
				return
			}
			params.Column5 = pgtype.Timestamptz{Time: t, Valid: true}
		}
		if v := c.Query("toDate"); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "toDate must be RFC3339"})
				return
			}
			params.Column6 = pgtype.Timestamptz{Time: t, Valid: true}
		}

		history, err := queries.ListMovementHistory(c.Request.Context(), params)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		res := make([]gin.H, 0, len(history))
		for _, h := range history {
			res = append(res, gin.H{
				"id":                 h.ID,
				"movementType":       h.MovementType,
				"rollId":             h.RollID,
				"barcode":            h.Barcode,
				"standardLength":     h.StandardLength,
				"productId":          h.ProductID,
				"productName":        h.ProductName,
				"colorCode":          h.ColorCode,
				"fromGodownId":       h.FromGodownID,
				"fromGodownName":     h.FromGodownName,
				"fromGodownLocation": h.FromGodownLocation,
				"toGodownId":         h.ToGodownID,
				"toGodownName":       h.ToGodownName,
				"toGodownLocation":   h.ToGodownLocation,
				"lengthDelta":        h.LengthDelta,
				"scannedCode":        h.ScannedCode,
				"transitComplete":    h.TransitComplete,
				"completed_at":       internal.FormatTime(h.CompletedOn),
				"remarks":            h.Remarks,
				"created_at":         internal.FormatTime(h.CreatedAt),
				"created_by":         h.CreatedByName,
				"completed_by":       h.CompletedByName,
			})
		}

		total := int64(0)
		if len(history) > 0 {
			total = history[0].TotalCount
		}
		c.JSON(http.StatusOK, gin.H{
			"data":       res,
			"pagination": paginationMeta(limit, offset, total),
		})
	}
}

// ── Godown inventory ──────────────────────────────────────────────────────────

func ListGodownInventory(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		godownID, ok := parseID(c, "godown_id")
		if !ok {
			return
		}
		items, err := queries.ListGodownInventory(c.Request.Context(), godownID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		res := make([]gin.H, 0, len(items))
		for _, item := range items {
			res = append(res, formatInventoryRow(item))
		}
		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

// ── Inventory by roll ─────────────────────────────────────────────────────────

func ListInventoryByRollId(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		rollID, ok := parseID(c, "roll_id")
		if !ok {
			return
		}
		items, err := queries.ListInventoryByRollId(c.Request.Context(), rollID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		res := make([]gin.H, 0, len(items))
		for _, item := range items {
			res = append(res, formatInventoryRollIdRow(item))
		}
		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

func ListInventoryByRollBarcode(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		rollBarcode := c.Param("roll_barcode")

		items, err := queries.ListInventoryByRollBarcode(c.Request.Context(), rollBarcode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		res := make([]gin.H, 0, len(items))
		for _, item := range items {
			res = append(res, formatInventoryRollBarcodeRow(item))
		}
		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

// ── Inventory by product ──────────────────────────────────────────────────────

func ListInventoryByProduct(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		productID, ok := parseID(c, "product_id")
		if !ok {
			return
		}
		items, err := queries.ListInventoryByProduct(c.Request.Context(), productID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		res := make([]gin.H, 0, len(items))
		for _, item := range items {
			res = append(res, formatInventoryProductRow(item))
		}
		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

// ── Summary ───────────────────────────────────────────────────────────────────

func GetInventorySummary(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		summary, err := queries.GetInventorySummary(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		res := make([]gin.H, 0, len(summary))
		for _, s := range summary {
			res = append(res, gin.H{
				"rollId":         s.RollID,
				"barcode":        s.Barcode,
				"standardLength": s.StandardLength,
				"minStockLength": s.MinStockLength,
				"productId":      s.ProductID,
				"productName":    s.ProductName,
				"colorCode":      s.ColorCode,
				"totalLength":    s.TotalLength,
				"belowMinStock":  s.BelowMinStock,
			})
		}
		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

// ── Shared formatter ──────────────────────────────────────────────────────────

func formatInventoryRow(item store.ListGodownInventoryRow) gin.H {
	return gin.H{
		"id":             item.ID,
		"godownId":       item.GodownID,
		"godownName":     item.GodownName,
		"godownLocation": item.GodownLocation,
		"rollId":         item.RollID,
		"barcode":        item.Barcode,
		"standardLength": item.StandardLength,
		"productId":      item.ProductID,
		"productName":    item.ProductName,
		"colorCode":      item.ColorCode,
		"totalLength":    item.TotalLength,
		"last_updated":   internal.FormatTime(item.UpdatedAt),
	}
}

func formatInventoryRollIdRow(item store.ListInventoryByRollIdRow) gin.H {
	return gin.H{
		"id":             item.ID,
		"godownId":       item.GodownID,
		"godownName":     item.GodownName,
		"godownLocation": item.GodownLocation,
		"rollId":         item.RollID,
		"barcode":        item.Barcode,
		"standardLength": item.StandardLength,
		"productId":      item.ProductID,
		"productName":    item.ProductName,
		"colorCode":      item.ColorCode,
		"totalLength":    item.TotalLength,
		"last_updated":   internal.FormatTime(item.UpdatedAt),
	}
}

func formatInventoryRollBarcodeRow(item store.ListInventoryByRollBarcodeRow) gin.H {
	return gin.H{
		"id":             item.ID,
		"godownId":       item.GodownID,
		"godownName":     item.GodownName,
		"godownLocation": item.GodownLocation,
		"rollId":         item.RollID,
		"barcode":        item.Barcode,
		"standardLength": item.StandardLength,
		"productId":      item.ProductID,
		"productName":    item.ProductName,
		"colorCode":      item.ColorCode,
		"totalLength":    item.TotalLength,
		"last_updated":   internal.FormatTime(item.UpdatedAt),
	}
}

func formatInventoryProductRow(item store.ListInventoryByProductRow) gin.H {
	return gin.H{
		"id":             item.ID,
		"godownId":       item.GodownID,
		"godownName":     item.GodownName,
		"godownLocation": item.GodownLocation,
		"rollId":         item.RollID,
		"barcode":        item.Barcode,
		"standardLength": item.StandardLength,
		"productId":      item.ProductID,
		"productName":    item.ProductName,
		"colorCode":      item.ColorCode,
		"totalLength":    item.TotalLength,
		"last_updated":   internal.FormatTime(item.UpdatedAt),
	}
}
