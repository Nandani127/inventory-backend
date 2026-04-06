package routes

import (
	"gk-decor/internal/handlers"
	"gk-decor/internal/middleware"
	"gk-decor/internal/store"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRoutes(router *gin.Engine, pool *pgxpool.Pool, s3Client *s3.Client) {
	queries := store.New(pool)

	api := router.Group("/api")

	// ── Public ────────────────────────────────────────────────────────────────
	api.POST("/login", handlers.Login(queries))

	// ── Authenticated ─────────────────────────────────────────────────────────
	auth := api.Group("/")
	auth.Use(middleware.RequireAuth())

	// Users
	auth.POST("/users", handlers.CreateUser(queries))
	auth.GET("/users", handlers.GetUsersExceptAdmin(queries))

	// Products
	auth.POST("/products", handlers.CreateProduct(queries))
	auth.GET("/products", handlers.ListProducts(queries))
	auth.POST("/products/image", handlers.UploadProductImage(s3Client))
	auth.GET("/products/search", handlers.SearchProducts(queries))
	auth.GET("/products/:id", handlers.GetProductByID(queries))
	auth.PUT("/products/:id", handlers.UpdateProduct(queries))
	auth.DELETE("/products/:id", handlers.DeleteProduct(queries))
	auth.GET("/product-name-list", handlers.GetProductList(queries))
	auth.GET("/product/image/:id", handlers.GetProductImage(queries))

	// Rolls
	auth.POST("/rolls", handlers.AddRoll(pool, queries))
	auth.GET("/rolls", handlers.ListRolls(queries))
	auth.GET("/rolls/:id", handlers.GetRollByID(queries))
	auth.GET("/rolls/barcode/:barcode", handlers.GetRollByBarcode(queries))
	auth.GET("/rolls/details/:barcode", handlers.GetRollDetailsByBarcode(queries))
	auth.GET("/rolls/by-product/:product_id", handlers.ListRollsByProduct(queries))
	auth.PUT("/rolls/:id", handlers.UpdateRoll(queries))
	auth.DELETE("/rolls/:id", handlers.DeleteRoll(queries))

	// Godowns
	auth.POST("/godowns", handlers.CreateGodown(queries))
	auth.GET("/godowns", handlers.ListGodowns(queries))
	auth.GET("/godowns/brief", handlers.BriefGodownList(queries))
	auth.PUT("/godowns/:id", handlers.UpdateGodown(queries))
	auth.DELETE("/godowns/:id", handlers.DeleteGodown(queries))

	// Inventory — IN / OUT
	auth.POST("/inventory/scan", handlers.AdjustInventoryByScan(pool, queries))

	// Inventory — two-step TRANSFER
	auth.POST("/inventory/transfer/initiate", handlers.InitiateTransfer(pool, queries))
	auth.POST("/inventory/transfer/complete", handlers.CompleteTransfer(pool, queries))
	auth.GET("/inventory/transfer/in-transit", handlers.ListInTransit(queries))
	auth.GET("/inventory/transfer-by-godown/in-transit", handlers.ListInTransitByGodown(queries))

	// Inventory — views
	// Query params for history: rollId, productId, godownId, movementType,
	//   fromDate (RFC3339), toDate (RFC3339), pageSize, pageNumber
	auth.GET("/inventory/movements", handlers.ListMovementHistory(queries))
	auth.GET("/inventory/godown/:godown_id", handlers.ListGodownInventory(queries))
	auth.GET("/inventory/roll/:roll_id", handlers.ListInventoryByRollId(queries))
	auth.GET("/inventory/roll/barcode/:roll_barcode", handlers.ListInventoryByRollBarcode(queries))
	auth.GET("/inventory/product/:product_id", handlers.ListInventoryByProduct(queries))
	auth.GET("/inventory/summary", handlers.GetInventorySummary(queries))
}
