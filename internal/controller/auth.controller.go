package controller

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/kodacampmain/koda-b10-gin/internal/apierror"
	"github.com/kodacampmain/koda-b10-gin/internal/dto"
	"github.com/kodacampmain/koda-b10-gin/internal/service"
)

type AuthController struct {
	as *service.AuthService
}

func NewAuthController(as *service.AuthService) *AuthController {
	return &AuthController{as: as}
}

func (a *AuthController) Register(c *gin.Context) {
	// bind body
	var body dto.Auth
	if err := c.ShouldBindWith(&body, binding.JSON); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg:     "internal server error",
			Success: false,
		})
		return
	}
	if err := a.as.CreateNewUser(c.Request.Context(), body); err != nil {
		log.Println(err.Error())
		if errors.Is(err, apierror.ErrDuplicate) {
			c.JSON(http.StatusConflict, dto.Response{
				Msg: err.Error(),
			})
			return
		}
		if errors.Is(err, apierror.ErrFailedRegister) {
			c.JSON(http.StatusInternalServerError, dto.Response{
				Msg: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "internal server error",
		})
		return
	}
	c.JSON(http.StatusCreated, dto.Response{
		Msg:     "register success",
		Success: true,
	})
}

func (a *AuthController) Login(c *gin.Context) {
	// bind body
	var body dto.Auth
	if err := c.ShouldBindWith(&body, binding.JSON); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg:     "internal server error",
			Success: false,
		})
		return
	}
	// jalankan service
	jwt, err := a.as.UserLogin(c.Request.Context(), body)
	if err != nil {
		log.Println(err.Error())
		if errors.Is(err, apierror.ErrWrongUsernameOrPassword) {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "internal server error",
		})
		return
	}
	c.JSON(http.StatusOK, dto.Response{
		Msg:     "Login Success",
		Success: true,
		Data: dto.LoginResponse{
			Token: jwt,
		},
	})
}
