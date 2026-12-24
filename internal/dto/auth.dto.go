package dto

type Auth struct {
	Username string `json:"username" example:"kodako"`
	Password string `json:"password" example:"12345"`
}

type LoginResponse struct {
	Token string `json:"token" example:"access-token"`
}

type RegisterSuccess struct {
	Msg     string `json:"message" example:"register success"`
	Success bool   `json:"success" example:"true"`
}

type RegisterError struct {
	Msg     string `json:"message" example:"username already used"`
	Success bool   `json:"success" example:"false"`
}

type LoginSuccess struct {
	Msg     string        `json:"message" example:"login success"`
	Success bool          `json:"success" example:"true"`
	Data    LoginResponse `json:"data"`
}

type LoginError struct {
	Msg     string `json:"message" example:"username or password is wrong"`
	Success bool   `json:"success" example:"false"`
}
