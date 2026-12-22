package router

import (
	"log"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kodacampmain/koda-b10-gin/internal/dto"
	"github.com/kodacampmain/koda-b10-gin/internal/middleware"
)

func InitRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	srv.Use(middleware.Cors, middleware.Mid(1))
	// setup route
	srv.GET("/", func(c *gin.Context) {
		// data := c.GetHeader("x-custom-header")
		// var msg strings.Builder
		// msg.WriteString("Telah diterima header x-custom-header bernilai ")
		// msg.WriteString(data)
		var header dto.CustomHeader
		if err := c.ShouldBindWith(&header, binding.Header); err != nil {
			log.Println(err.Error())
			c.JSON(http.StatusInternalServerError, dto.Response{
				Msg:     "internal server error",
				Success: false,
			})
			return
		}
		c.JSON(http.StatusOK, dto.Response{
			Msg:     "ok",
			Success: true,
			Data:    header,
		})
	})
	srv.GET("/b", func(c *gin.Context) {
		// c.JSON(http.StatusOK, gin.H{
		// 	"pesan": "Hello",
		// })
		c.JSON(http.StatusOK, dto.Response{
			Msg:     "Hello",
			Success: true,
		})
	})
	srv.POST("/", func(c *gin.Context) {
		var movies dto.Movies
		if err := c.ShouldBindWith(&movies, binding.JSON); err != nil {
			log.Println(err.Error())
			// regexp.MustCompile(`Movies.Rating(.)*lte(.)*`)
			// if strings.Contains(err.Error(), "Movies.Rating") {
			// 	if strings.Contains()
			// }
			// apierror.GetMovieError()
			c.JSON(http.StatusInternalServerError, dto.Response{
				Msg:     "internal server error",
				Success: false,
			})
			return
		}
		c.JSON(http.StatusOK, dto.Response{
			Msg:     "ok",
			Success: true,
			Data:    movies,
		})
	})
	srv.PATCH("/", func(c *gin.Context) {
		var movies dto.Movies
		if err := c.ShouldBindWith(&movies, binding.Form); err != nil {
			log.Println(err.Error())
			c.JSON(http.StatusInternalServerError, dto.Response{
				Msg:     "internal server error",
				Success: false,
			})
			return
		}
		origin := c.GetHeader("Origin")
		allowedOrigin := []string{"http://localhost:5500", "http://localhost:5450"}
		if slices.Contains(allowedOrigin, origin) {
			c.Header("Access-Control-Allow-Origin", origin)
		}
		c.JSON(http.StatusOK, dto.Response{
			Msg:     "ok",
			Success: true,
			Data:    movies,
		})
	})
	initArticleRouter(srv)
	initProductRouter(srv, pool)
	initAuthRouter(srv, pool)
	// srv.OPTIONS("/*route", func(c *gin.Context) {
	// 	origin := c.GetHeader("Origin")
	// 	allowedOrigin := []string{"http://localhost:5500", "http://localhost:5450"}
	// 	if slices.Contains(allowedOrigin, origin) {
	// 		c.Header("Access-Control-Allow-Origin", origin)
	// 	}
	// 	allowedMethods := []string{http.MethodGet, http.MethodPost, http.MethodHead, http.MethodPatch}
	// 	c.Header("Access-Control-Allow-Methods", strings.Join(allowedMethods, ", "))
	// 	allowedHeaders := []string{"Content-Type", "Content-Length"}
	// 	c.Header("Access-Control-Allow-Headers", strings.Join(allowedHeaders, ", "))
	// 	c.AbortWithStatus(http.StatusNoContent)
	// })
	srv.GET("/token", middleware.CheckToken, func(c *gin.Context) {
		userid, exists := c.Get("userid")
		if !exists {
			c.JSON(http.StatusUnauthorized, dto.Response{
				Msg: "please login again",
			})
			return
		}
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, dto.Response{
				Msg: "please login again",
			})
			return
		}
		c.JSON(http.StatusOK, dto.Response{
			Msg:     "ok",
			Success: true,
			Data: gin.H{
				"userid": userid,
				"role":   role,
			},
		})
	})
}

// func GetFromContext()
