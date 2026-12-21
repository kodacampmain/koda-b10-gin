package router

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kodacampmain/koda-b10-gin/internal/dto"
)

func initArticleRouter(srv *gin.Engine) {
	articleRouter := srv.Group("article")
	articleRouter.GET("/search", func(c *gin.Context) {
		// q := c.Query("q")
		// page := c.Query("page")
		// tags := c.QueryArray("tags")

		var articleQ dto.ArticleQuery
		if err := c.ShouldBindQuery(&articleQ); err != nil {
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
			// Data: gin.H{
			// 	"query":   q,
			// 	"halaman": page,
			// 	"tag":     strings.Join(tags, ", "),
			// },
			Data: articleQ,
		})
	})
	articleRouter.GET("/:id/:slug", func(c *gin.Context) {
		paramId := c.Param("id")
		paramSlug := c.Param("slug")
		id, err := strconv.Atoi(paramId)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     "id have to be a number",
				Success: false,
			})
			return
		}
		if id < 100 {
			c.JSON(http.StatusForbidden, dto.Response{
				Msg:     "no access allowed",
				Success: false,
			})
			return
		}
		// origin := c.GetHeader("Origin")
		// allowedOrigin := []string{"http://localhost:5500", "http://localhost:5400"}
		// if slices.Contains(allowedOrigin, origin) {
		// 	c.Header("Access-Control-Allow-Origin", origin)
		// }
		c.JSON(http.StatusOK, dto.Response{
			Msg:     "ok",
			Success: true,
			Data: gin.H{
				"slug": paramSlug,
				"id":   id,
			},
		})
	})
}
