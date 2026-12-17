package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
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
	id := c.Param("id")
	// price := c.Query("price")
	product, err := p.ps.GetById(c.Request.Context(), id)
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
		Data:    product,
	})
}
