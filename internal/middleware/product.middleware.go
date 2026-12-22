package middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/kodacampmain/koda-b10-gin/internal/dto"
)

func ProductPermit(allowedPermit string) gin.HandlerFunc {
	return func(c *gin.Context) {
		permission := c.GetHeader("x-permission")
		if permission == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Response{
				Msg: "please login first",
			})
			return
		}
		permissions := strings.Split(permission, ", ")
		if slices.IndexFunc(permissions, func(permit string) bool {
			return permit == allowedPermit
		}) == -1 {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.Response{
				Msg: "forbidden access",
			})
			return
		}
		c.Next()
	}
}
