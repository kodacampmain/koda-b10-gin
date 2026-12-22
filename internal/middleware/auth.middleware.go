package middleware

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/kodacampmain/koda-b10-gin/internal/apierror"
	"github.com/kodacampmain/koda-b10-gin/internal/dto"
	"github.com/kodacampmain/koda-b10-gin/pkg/token"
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

func CheckToken(c *gin.Context) {
	bearer := c.GetHeader("Authorization")
	if bearer == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Response{
			Msg: "please login first",
		})
		return
	}

	splitToken := strings.Split(bearer, " ")
	if splitToken[0] != "Bearer" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Response{
			Msg: "wrong token type",
		})
		return
	}

	var claims token.Claims
	if err := claims.Decode(splitToken[1]); err != nil {
		log.Println(err.Error())
		if errors.Is(err, jwt.ErrInvalidKey) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Response{
				Msg: "invalid session",
			})
			return
		}
		if errors.Is(err, jwt.ErrTokenExpired) || errors.Is(err, jwt.ErrTokenInvalidIssuer) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Response{
				Msg: "please login again",
			})
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, dto.Response{
			Msg: apierror.ErrInternalServerError.Error(),
		})
		return
	}
	// attach claims ke context
	c.Set("userid", claims.UserId)
	c.Set("role", claims.Role)

	c.Next()
}
