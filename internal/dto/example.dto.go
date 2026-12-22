package dto

import "mime/multipart"

type ExpBody struct {
	CustomName string                `form:"custom-name"`
	Image      *multipart.FileHeader `form:"image"`
}
