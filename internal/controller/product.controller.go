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

type ProductController struct {
	ps service.ProductService
}

func NewProductController(ps service.ProductService) *ProductController {
	return &ProductController{
		ps: ps,
	}
}

func (p *ProductController) GetAll(c *gin.Context) {
	// permission := c.GetHeader("x-permission")
	// if permission == "" {
	// 	c.JSON(http.StatusUnauthorized, dto.Response{
	// 		Msg: "please login first",
	// 	})
	// 	return
	// }
	// permissions := strings.Split(permission, ", ")
	// if slices.IndexFunc(permissions, func(permit string) bool {
	// 	return permit == "products"
	// }) == -1 {
	// 	c.JSON(http.StatusForbidden, dto.Response{
	// 		Msg: "forbidden access",
	// 	})
	// 	return
	// }
	products, err := p.ps.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg:     err.Error(),
			Success: false,
		})
		return
	}
	c.JSON(http.StatusOK, dto.Response{
		Msg:     "ok",
		Success: true,
		Data:    products,
	})
}
func (p *ProductController) GetById(c *gin.Context) {
	// permission := c.GetHeader("x-permission")
	// if permission == "" {
	// 	c.JSON(http.StatusUnauthorized, dto.Response{
	// 		Msg: "please login first",
	// 	})
	// 	return
	// }
	// permissions := strings.Split(permission, ", ")
	// if slices.IndexFunc(permissions, func(permit string) bool {
	// 	return permit == "product"
	// }) == -1 {
	// 	c.JSON(http.StatusForbidden, dto.Response{
	// 		Msg: "forbidden access",
	// 	})
	// 	return
	// }
	id := c.Param("id")
	// price := c.Query("price")
	product, err := p.ps.GetById(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, apierror.ErrNoProduct) {
			c.JSON(http.StatusNotFound, dto.Response{
				Msg:     err.Error(),
				Success: false,
				Data:    []any{},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg:     err.Error(),
			Success: false,
		})
		return
	}
	c.JSON(http.StatusOK, dto.Response{
		Msg:     "ok",
		Success: true,
		Data:    product,
	})
}

func (p *ProductController) AddProduct(c *gin.Context) {
	var body dto.Product
	if err := c.ShouldBindWith(&body, binding.JSON); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "internal server error",
		})
		return
	}
	if err := p.ps.AddProduct(c.Request.Context(), body); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "internal server error",
		})
		return
	}
	c.JSON(http.StatusCreated, dto.Response{
		Msg:     "product created",
		Success: true,
	})
}
