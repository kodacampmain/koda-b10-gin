package router

import (
	"fmt"
	"log"
	"net/http"
	"path"
	"regexp"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kodacampmain/koda-b10-gin/internal/dto"
	"github.com/kodacampmain/koda-b10-gin/internal/middleware"

	_ "github.com/kodacampmain/koda-b10-gin/docs"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func InitRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	// docs.SwaggerInfo.Host = os.Getenv()
	srv.Use(middleware.Cors)
	srv.Static("img", path.Join("public", "img"))
	srv.Static("docs", path.Join("public", "docs"))
	srv.GET("/documentation/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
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
	srv.GET("/token", middleware.CheckToken, TokenHandler)
	srv.POST("/upload", UploadHandler)
}

// Upload
//
//	@Summary		File Upload
//	@Description	Uploading an image with maximum size of 2MB
//	@Tags			Upload
//	@Accept			mpfd
//	@Produce		json
//	@Param			body	formData	dto.ExpBody	true	"Upload Body"
//	@Param			image	formData	file		true	"Upload File"
//	@Success		201		{object}	UploadSuccess
//	@Failure		500		{object}	dto.ResponseInternalServerError
//	@Failure		422		{object}	UploadValidationError
//	@Router			/upload [post]
func UploadHandler(c *gin.Context) {
	var body dto.ExpBody
	if err := c.ShouldBindWith(&body, binding.FormMultipart); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "internal server error",
		})
		return
	}
	// validasi lalu simpan file
	// validasi ukuran dan mime type
	// asumsi percaya sm filename (trust)
	mime := body.Image.Header.Get("Content-Type")
	r := regexp.MustCompile("image/(jpeg|png)")
	// if mime != "image/png" {
	if !r.Match([]byte(mime)) {
		c.JSON(http.StatusUnprocessableEntity, dto.Response{
			Msg: "image must be png/jpeg",
		})
		return
	}
	var maxSize = 2 * 1000 * 1000
	if body.Image.Size > int64(maxSize) {
		c.JSON(http.StatusUnprocessableEntity, dto.Response{
			Msg: "image must be at most 2MB",
		})
		return
	}
	extName := path.Ext(body.Image.Filename)
	filename := fmt.Sprintf("%d-%s%s", time.Now().UnixNano(), body.CustomName, extName)
	dst := path.Join("public", "img", filename)
	if err := c.SaveUploadedFile(body.Image, dst); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "internal server error",
		})
		return
	}
	c.JSON(http.StatusOK, dto.Response{
		Msg:     "ok",
		Success: true,
		Data: gin.H{
			"path": path.Join("img", filename),
		},
	})

}

// Token
//
//	@Summary		Use token
//	@Description	check token from header
//	@Tags			token
//	@Produce		json
//	@security		Bearer Token
//	@Success		200				{object}	dto.Response
//	@Failure		401				{object}	UnauthorizedResponse
//	@Router			/token [get]
func TokenHandler(c *gin.Context) {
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
}

type UploadValidationError struct {
	Msg     string `json:"message" example:"image must be at most 2MB,image must be png/jpeg"`
	Success bool   `json:"success" example:"false"`
}
type UploadSuccess struct {
	Msg     string     `json:"message" example:"ok"`
	Success bool       `json:"success" example:"true"`
	Data    UploadData `json:"data"`
}
type UploadData struct {
	Path string `json:"path" example:"/img/your-image-url.jpeg"`
}

type UnauthorizedResponse struct {
	Msg     string `json:"message" example:"please login again"`
	Success bool   `json:"success" example:"false"`
}
