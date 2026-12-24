package dto

type Response struct {
	Msg     string `json:"message"`
	Success bool   `json:"success"`
	Data    any    `json:"data"`
}

type ResponseInternalServerError struct {
	Msg     string `json:"message" example:"internal server error"`
	Success bool   `json:"success" example:"false"`
}
