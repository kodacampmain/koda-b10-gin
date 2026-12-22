package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kodacampmain/koda-b10-gin/internal/controller"
	"github.com/kodacampmain/koda-b10-gin/internal/repository"
	"github.com/kodacampmain/koda-b10-gin/internal/service"
)

func initAuthRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	authRouter := srv.Group("/auth")

	ar := repository.NewAuthRepo(pool)
	as := service.NewAuthService(ar)
	ac := controller.NewAuthController(as)

	authRouter.POST("/new", ac.Register)
	authRouter.POST("/", ac.Login)
}
