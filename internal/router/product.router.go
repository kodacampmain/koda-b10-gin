package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kodacampmain/koda-b10-gin/internal/controller"
	"github.com/kodacampmain/koda-b10-gin/internal/repository"
	"github.com/kodacampmain/koda-b10-gin/internal/service"
)

func initProductRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	productRouter := srv.Group("products")

	productRepository := repository.NewProductRepository(pool)
	productService := service.NewProductService(productRepository)
	productController := controller.NewProductController(*productService)

	productRouter.GET("/", productController.GetAll)
	productRouter.GET("/:id", productController.GetById)
}
