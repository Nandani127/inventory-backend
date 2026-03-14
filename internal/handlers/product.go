package handlers

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"gk-decor/internal/store"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type addProductReq struct {
	Name        string          `json:"name" binding:"required"`
	Description *string         `json:"description"`
	Category    *string         `json:"category"`
	Price       *pgtype.Numeric `json:"price"`
	ColorCode   string          `json:"colorCode" binding:"required"`
	Length      pgtype.Numeric  `json:"length" binding:"required"`
	MinStock    *pgtype.Numeric `json:"minStock"`
	GodownId    int32           `json:"godownId" binding:"required"`
	Quantity    int32           `json:"quantity"`
	CreatedBy   int32           `json:"-"`
}

type updateProductReq struct {
	Name        string          `json:"name" binding:"required"`
	Description *string         `json:"description"`
	Category    *string         `json:"category"`
	Price       *pgtype.Numeric `json:"price"`
	ColorCode   string          `json:"colorCode" binding:"required"`
	Length      pgtype.Numeric  `json:"length" binding:"required"`
	MinStock    *pgtype.Numeric `json:"minStock"`
	UpdatedBy   int32           `json:"-"`
}

func AddProduct(pool *pgxpool.Pool, queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req addProductReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var price pgtype.Numeric
		if req.Price != nil {
			price = *req.Price
		}

		var minStock pgtype.Numeric
		if req.MinStock != nil {
			minStock = *req.MinStock
		}

		barcode := generateProductBarcode(req.Name, req.ColorCode, req.Length)

		createdBy := int32(4)

		product, err := queries.UpsertProductSKU(c.Request.Context(), store.UpsertProductSKUParams{
			Name:           req.Name,
			Description:    req.Description,
			Category:       req.Category,
			Price:          price,
			ColorCode:      req.ColorCode,
			Barcode:        barcode,
			StandardLength: req.Length,
			MinStockLength: minStock,
			CreatedBy:      &createdBy,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		stockLength := multiplyNumericByInt32(req.Length, req.Quantity)

		_, err = queries.IncreaseInventoryByBarcode(c.Request.Context(), store.IncreaseInventoryByBarcodeParams{
			Barcode:     barcode,
			GodownID:    req.GodownId,
			StockLength: stockLength,
			CreatedBy:   &createdBy,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		_, err = queries.CreateInventoryMovement(c.Request.Context(), store.CreateInventoryMovementParams{
			ScannedCode:  barcode,
			FromGodownID: nil,
			ToGodownID:   &req.GodownId,
			MovementType: "IN",
			LengthDelta:  stockLength,
			Remarks:      func(s string) *string { return &s }("New product added in godown inventory"),
			CreatedBy:    &createdBy,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		res := map[string]interface{}{
			"id":          product.ID,
			"name":        product.Name,
			"description": product.Description,
			"category":    product.Category,
			"price":       product.Price,
			"colorCode":   product.ColorCode,
			"barcode":     product.Barcode,
			"length":      product.StandardLength,
			"quantity":    req.Quantity,
			"totalLength": stockLength,
			"minStock":    product.MinStockLength,
		}

		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

func generateProductBarcode(name, colorCode string, length pgtype.Numeric) string {
	identity := fmt.Sprintf("%s|%s|%s",
		strings.ToUpper(strings.TrimSpace(name)),
		strings.ToUpper(strings.TrimSpace(colorCode)),
		normalizeNumeric(length),
	)

	hash := sha1.Sum([]byte(identity))
	return "PRD-" + strings.ToUpper(hex.EncodeToString(hash[:6]))
}

func normalizeNumeric(value pgtype.Numeric) string {
	if !value.Valid || value.Int == nil {
		return "0"
	}

	isNegative := value.Int.Sign() < 0
	abs := new(big.Int).Abs(value.Int)
	text := abs.String()

	if value.Exp == 0 {
		if isNegative {
			return "-" + text
		}
		return text
	}

	if value.Exp > 0 {
		text = text + strings.Repeat("0", int(value.Exp))
		if isNegative {
			return "-" + text
		}
		return text
	}

	scale := int(-value.Exp)
	if len(text) <= scale {
		text = strings.Repeat("0", scale-len(text)+1) + text
	}

	decimalIndex := len(text) - scale
	integerPart := text[:decimalIndex]
	fractionPart := strings.TrimRight(text[decimalIndex:], "0")

	if fractionPart == "" {
		if isNegative {
			return "-" + integerPart
		}
		return integerPart
	}

	normalized := integerPart + "." + fractionPart
	if isNegative {
		return "-" + normalized
	}
	return normalized
}

func multiplyNumericByInt32(value pgtype.Numeric, multiplier int32) pgtype.Numeric {
	if !value.Valid || value.Int == nil {
		return pgtype.Numeric{}
	}

	result := new(big.Int).Mul(value.Int, big.NewInt(int64(multiplier)))
	return pgtype.Numeric{
		Int:   result,
		Exp:   value.Exp,
		Valid: true,
	}
}

func ListAllProducts(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		pageSize, err := strconv.ParseInt(c.Query("pageSize"), 10, 32)
		if err != nil || pageSize <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page size"})
			return
		}
		pageNo, err := strconv.ParseInt(c.Query("pageNumber"), 10, 32)
		if err != nil || pageNo <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid page number"})
			return
		}

		limit := int32(pageSize)
		offset := int32((pageNo - 1) * pageSize)

		products, err := queries.ListProducts(c.Request.Context(), store.ListProductsParams{
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)

		res := make([]map[string]interface{}, 0, len(products))
		for _, product := range products {
			res = append(res, map[string]interface{}{
				"id":          product.ID,
				"name":        product.Name,
				"description": product.Description,
				"category":    product.Category,
				"price":       product.Price,
				"colorCode":   product.ColorCode,
				"length":      product.StandardLength,
				"minStock":    product.MinStockLength,
				"barcode":     product.Barcode,
				"created_at":  product.CreatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
				"updated_at":  product.UpdatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
			})
		}

		totalProducts := int64(0)
		if len(products) > 0 {
			totalProducts = products[0].TotalProducts
		}

		totalPages := int64(0)
		if totalProducts > 0 {
			totalPages = (totalProducts + int64(limit) - 1) / int64(limit)
		}

		c.JSON(http.StatusOK, gin.H{
			"data": res,
			"pagination": gin.H{
				"pageNumber":    pageNo,
				"pageSize":      pageSize,
				"totalProducts": totalProducts,
				"totalPages":    totalPages,
			},
		})
	}
}

func GetProductByID(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product id"})
			return
		}

		product, err := queries.GetProductByID(c.Request.Context(), int32(id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)
		res := map[string]interface{}{
			"id":          product.ID,
			"name":        product.Name,
			"description": product.Description,
			"category":    product.Category,
			"price":       product.Price,
			"colorCode":   product.ColorCode,
			"barcode":     product.Barcode,
			"length":      product.StandardLength,
			"minStock":    product.MinStockLength,
			"created_at":  product.CreatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
			"updated_at":  product.UpdatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
		}

		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

func GetProductsByName(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.Query("name")
		if name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
			return
		}

		products, err := queries.GetProductsByName(c.Request.Context(), name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)
		res := make([]map[string]interface{}, 0, len(products))
		for _, product := range products {
			res = append(res, map[string]interface{}{
				"id":          product.ID,
				"name":        product.Name,
				"description": product.Description,
				"category":    product.Category,
				"price":       product.Price,
				"colorCode":   product.ColorCode,
				"barcode":     product.Barcode,
				"length":      product.StandardLength,
				"minStock":    product.MinStockLength,
				"created_at":  product.CreatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
				"updated_at":  product.UpdatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
			})
		}

		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

func UpdateProduct(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product id"})
			return
		}

		var req updateProductReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var price pgtype.Numeric
		if req.Price != nil {
			price = *req.Price
		}

		updatedBy := int32(4)

		product, err := queries.UpdateProduct(c.Request.Context(), store.UpdateProductParams{
			ID:             int32(id),
			Name:           req.Name,
			Description:    req.Description,
			Category:       req.Category,
			Price:          price,
			ColorCode:      req.ColorCode,
			StandardLength: req.Length,
			MinStockLength: *req.MinStock,
			UpdatedBy:      &updatedBy,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ist := time.FixedZone("IST", 5*60*60+30*60)
		res := map[string]interface{}{
			"id":          product.ID,
			"name":        product.Name,
			"description": product.Description,
			"category":    product.Category,
			"price":       product.Price,
			"colorCode":   product.ColorCode,
			"length":      product.StandardLength,
			"minStock":    product.MinStockLength,
			"updated_at":  product.UpdatedAt.Time.In(ist).Format("2006-01-02T15:04:05Z07:00"),
		}

		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

func DistinctProduct(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		product, err := queries.GetDistinctProducts(c.Request.Context(), store.GetDistinctProductsParams{
			Limit:  10,
			Offset: 0,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": product})
	}
}
