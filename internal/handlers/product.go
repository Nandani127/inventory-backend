package handlers

import (
	"context"
	"errors"
	"fmt"
	"gk-decor/internal"
	"gk-decor/internal/middleware"
	"gk-decor/internal/store"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// ── Create ────────────────────────────────────────────────────────────────────

type createProductReq struct {
	Name           string         `json:"name"      binding:"required"`
	ColorCode      string         `json:"colorCode" binding:"required"`
	Description    *string        `json:"description"`
	Image          *string        `json:"image"`
	MinStockLength pgtype.Numeric `json:"minStockLength"`
	Remark         *string        `json:"remark"`
}

func CreateProduct(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createProductReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		callerID := middleware.GetUserID(c)

		p, err := queries.CreateProduct(c.Request.Context(), store.CreateProductParams{
			Name:           req.Name,
			ColorCode:      req.ColorCode,
			Description:    req.Description,
			Image:          req.Image,
			MinStockLength: req.MinStockLength,
			Remark:         req.Remark,
			CreatedBy:      &callerID,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				c.JSON(http.StatusConflict, gin.H{"error": "product already exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"data": formatProduct(p)})
	}
}

func UploadProductImage(s3Client *s3.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, header, err := c.Request.FormFile("image")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no image provided"})
			return
		}
		defer file.Close()

		// Generate unique filename
		ext := filepath.Ext(header.Filename)
		filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)

		// Upload to R2
		_, err = s3Client.PutObject(context.TODO(), &s3.PutObjectInput{
			Bucket:      aws.String(os.Getenv("R2_BUCKET")),
			Key:         aws.String(filename),
			Body:        file,
			ContentType: aws.String(header.Header.Get("Content-Type")),
		})
		if err != nil {
			fmt.Println("error", err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		imageURL := fmt.Sprintf("%s/%s", os.Getenv("R2_PUBLIC_URL"), filename)
		c.JSON(http.StatusOK, gin.H{"url": imageURL})
	}
}

// ── List ──────────────────────────────────────────────────────────────────────

func ListProducts(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, offset, ok := parsePagination(c)
		if !ok {
			return
		}
		products, err := queries.ListProducts(c.Request.Context(), store.ListProductsParams{
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		res := make([]gin.H, 0, len(products))
		for _, p := range products {
			res = append(res, formatProductRow(p.ID, p.CreatedAt, p.UpdatedAt,
				p.Name, p.ColorCode, p.Description, p.Image, p.MinStockLength, p.Remark, p.Status))
		}

		total := int64(0)
		if len(products) > 0 {
			total = products[0].TotalCount
		}
		c.JSON(http.StatusOK, gin.H{
			"data":       res,
			"pagination": paginationMeta(limit, offset, total),
		})
	}
}

// ── Get Product List ──────────────────────────────────────────────────────────────────────

func GetProductList(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		products, err := queries.GetProductsName(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": products,
		})
	}
}

// ── Search ────────────────────────────────────────────────────────────────────

func SearchProducts(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, offset, ok := parsePagination(c)
		if !ok {
			return
		}

		// Convert empty strings to empty strings (NULL passed to DB for proper filtering)
		name := c.Query("name")
		colorCode := c.Query("colorCode")

		products, err := queries.SearchProducts(c.Request.Context(), store.SearchProductsParams{
			Column1: name,
			Column2: colorCode,
			Limit:   limit,
			Offset:  offset,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		res := make([]gin.H, 0, len(products))
		for _, p := range products {
			res = append(res, formatProductRow(p.ID, p.CreatedAt, p.UpdatedAt,
				p.Name, p.ColorCode, p.Description, p.Image, p.MinStockLength, p.Remark, p.Status))
		}
		total := int64(0)
		if len(products) > 0 {
			total = products[0].TotalCount
		}
		c.JSON(http.StatusOK, gin.H{
			"data":       res,
			"pagination": paginationMeta(limit, offset, total),
		})
	}
}

// ── Get by ID (with rolls) ────────────────────────────────────────────────────

func GetProductByID(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		p, err := queries.GetProductByID(c.Request.Context(), id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		rolls, err := queries.ListRollsByProduct(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		rollsRes := make([]gin.H, 0, len(rolls))
		for _, r := range rolls {
			rollsRes = append(rollsRes, formatRollBasic(r))
		}

		variants, err := queries.ListOtherVariantsByName(c.Request.Context(), store.ListOtherVariantsByNameParams{
			Name:      p.Name,
			CurrentID: p.ID,
			ColorCode: p.ColorCode,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		variantsRes := make([]gin.H, 0, len(variants))
		for _, v := range variants {
			variantsRes = append(variantsRes, formatProductRow(v.ID, v.CreatedAt, v.UpdatedAt,
				v.Name, v.ColorCode, v.Description, v.Image, v.MinStockLength, v.Remark, v.Status))
		}

		res := formatProductRow(p.ID, p.CreatedAt, p.UpdatedAt,
			p.Name, p.ColorCode, p.Description, p.Image, p.MinStockLength, p.Remark, p.Status)
		res["rolls"] = rollsRes
		res["otherVariants"] = variantsRes
		res["total_avail_length"] = p.TotalAvailLength
		c.JSON(http.StatusOK, gin.H{"data": res})
	}
}

// ── Update ────────────────────────────────────────────────────────────────────

type updateProductReq struct {
	Name           string         `json:"name"      binding:"required"`
	ColorCode      string         `json:"colorCode" binding:"required"`
	Description    string         `json:"description"`
	Image          string         `json:"image"`
	MinStockLength pgtype.Numeric `json:"minStockLength"`
	Remark         string         `json:"remark"`
	Status         string         `json:"status" binding:"required,oneof=in-stock deactivated out-of-stock"`
}

func UpdateProduct(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		var req updateProductReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		callerID := middleware.GetUserID(c)

		p, err := queries.UpdateProduct(c.Request.Context(), store.UpdateProductParams{
			ID:             id,
			Name:           req.Name,
			ColorCode:      req.ColorCode,
			Description:    &req.Description,
			Image:          &req.Image,
			MinStockLength: req.MinStockLength,
			Remark:         &req.Remark,
			Status:         req.Status,
			UpdatedBy:      &callerID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": formatProductRow(p.ID, p.CreatedAt, p.UpdatedAt,
			p.Name, p.ColorCode, p.Description, p.Image, p.MinStockLength, p.Remark, p.Status)})
	}
}

// ── Delete ────────────────────────────────────────────────────────────────────

func DeleteProduct(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		callerID := middleware.GetUserID(c)
		if err := queries.SoftDeleteProduct(c.Request.Context(), store.SoftDeleteProductParams{
			ID:        id,
			DeletedBy: &callerID,
		}); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "product deleted"})
	}
}

func GetProductImage(queries *store.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}

		imageUrl, err := queries.GetProductImage(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": imageUrl,
		})
	}
}

// ── Formatters ────────────────────────────────────────────────────────────────

// formatProduct formats a CreateProductRow (returned by CreateProduct query).
func formatProduct(p store.CreateProductRow) gin.H {
	return formatProductRow(p.ID, p.CreatedAt, p.UpdatedAt,
		p.Name, p.ColorCode, p.Description, p.Image, p.MinStockLength, p.Remark, "")
}

// formatProductRow is the shared formatter for all product query result types.
func formatProductRow(
	id int32,
	createdAt, updatedAt pgtype.Timestamptz,
	name, colorCode string,
	description *string,
	image *string, minStockLength pgtype.Numeric, remark *string,
	status string,
) gin.H {
	h := gin.H{
		"id":               id,
		"name":             name,
		"colorCode":        colorCode,
		"description":      description,
		"image":            image,
		"min_stock_length": minStockLength,
		"remark":           remark,
		"created_at":       internal.FormatTime(createdAt),
		"updated_at":       internal.FormatTime(updatedAt),
	}
	if status != "" {
		h["status"] = status
	}
	return h
}

// nullableString converts an empty string to nil, otherwise returns a pointer.
func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// paginationMeta builds the standard pagination envelope.
func paginationMeta(limit, offset int32, total int64) gin.H {
	totalPages := int64(0)
	if limit > 0 && total > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}
	return gin.H{
		"pageSize":   limit,
		"pageNumber": pageNumber(offset, limit),
		"total":      total,
		"totalPages": totalPages,
	}
}
