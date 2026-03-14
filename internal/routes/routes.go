package routes

import (
	"gk-decor/internal/handlers"
	"gk-decor/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRoutes(router *gin.Engine, pool *pgxpool.Pool) {
	api := router.Group("/api")

	queries := store.New(pool)

	api.POST("/login", handlers.Login(queries))

	api.POST("/users", handlers.CreateUser(queries))
	api.GET("/users", handlers.GetUsersExceptAdmin(queries))

	api.POST("/products", handlers.AddProduct(pool, queries))
	api.GET("/product-names", handlers.DistinctProduct(queries))
	api.GET("/products", handlers.ListAllProducts(queries))
	api.GET("/products/search", handlers.GetProductsByName(queries))
	api.GET("/products/:id", handlers.GetProductByID(queries))
	api.PUT("/products/:id", handlers.UpdateProduct(queries))

	api.POST("/godowns", handlers.CreateGodown(queries))
	api.GET("/godowns", handlers.ListGodowns(queries))
	api.PUT("/godowns/:id", handlers.UpdateGodown(queries))
	api.DELETE("/godowns/:id", handlers.DeleteGodown(queries))
	api.GET("/brief-godowns-list", handlers.BriefGodownList(queries))

	api.POST("/inventory/scan", handlers.AdjustInventoryByScan(pool, queries))
	api.GET("/inventory/godowns/:godown_id", handlers.ListGodownInventory(queries))
	api.GET("/inventory/products/:product_id", handlers.ListProductInventory(queries))
	api.GET("/inventory/products-name/:product_name", handlers.ListProductNameInventory(queries))
}
