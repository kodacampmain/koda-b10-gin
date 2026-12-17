package dto

type Response struct {
	Msg     string `json:"message"`
	Success bool   `json:"success"`
	Data    any    `json:"data"`
}
