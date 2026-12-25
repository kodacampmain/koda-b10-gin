package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kodacampmain/koda-b10-gin/internal/controller"
	"github.com/kodacampmain/koda-b10-gin/internal/middleware"
	"github.com/kodacampmain/koda-b10-gin/internal/repository"
	"github.com/kodacampmain/koda-b10-gin/internal/service"
)

func initProductRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	productRouter := srv.Group("products")

	productRepository := repository.NewProductRepository()
	productService := service.NewProductService(productRepository, pool)
	productController := controller.NewProductController(*productService)

	// productRouter.Use()
	productRouter.GET("/", middleware.ProductPermit("products"), productController.GetAll)
	productRouter.GET("/:id", middleware.ProductPermit("product"), productController.GetById)
	productRouter.POST("/", productController.AddProduct)
}
