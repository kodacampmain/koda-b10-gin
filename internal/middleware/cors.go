package middleware

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

func Cors(c *gin.Context) {
	// start := time.Now()
	// fmt.Println("cors middleware")
	// c.Header("x-aaa-x", "loh")

	origin := c.GetHeader("Origin")
	allowedOrigin := []string{"http://localhost:5500", "http://localhost:5450"}
	if slices.Contains(allowedOrigin, origin) {
		c.Header("Access-Control-Allow-Origin", origin)
	}
	if c.Request.Method == http.MethodOptions {
		allowedMethods := []string{http.MethodGet, http.MethodPost, http.MethodHead, http.MethodPatch}
		c.Header("Access-Control-Allow-Methods", strings.Join(allowedMethods, ", "))
		allowedHeaders := []string{"Content-Type", "Content-Length"}
		c.Header("Access-Control-Allow-Headers", strings.Join(allowedHeaders, ", "))
		c.AbortWithStatus(http.StatusNoContent)
		return
	}
	c.Next()
	// dur := time.Since(start)
	// fmt.Println("cors middleware", dur)
}

func Mid(a int) gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("mid middleware", a)
		c.Next()
		fmt.Println("mid middleware", a)
	}
}
