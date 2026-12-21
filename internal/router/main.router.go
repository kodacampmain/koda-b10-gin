package router

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kodacampmain/koda-b10-gin/internal/dto"
)

func InitRouter(srv *gin.Engine, pool *pgxpool.Pool) {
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
		c.JSON(http.StatusOK, dto.Response{
			Msg:     "ok",
			Success: true,
			Data:    movies,
		})
	})
	initArticleRouter(srv)
	initProductRouter(srv, pool)
}
