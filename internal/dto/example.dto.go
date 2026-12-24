package dto

import "mime/multipart"

type ExpBody struct {
	CustomName string                `form:"custom-name" validate:"required" example:"koda,dako"`
	Image      *multipart.FileHeader `form:"image" swaggerignore:"true"`
	// Image      *multipart.FileHeader `form:"image" swaggertype:"primitive,string" format:"binary"`
}
