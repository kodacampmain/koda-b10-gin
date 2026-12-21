package middleware

import (
	"github.com/gin-gonic/gin"
)

func Rbac(allowedRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// cek role apakah sesuai
		// kalau sesuai maka teruskan
		// kalau tidak, maka abort
		// c.AbortWithStatusJSON()
		// role := c.GetHeader("x-role")
		// if slices.IndexFunc()
	}
}
