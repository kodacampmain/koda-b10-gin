package dto

type CustomHeader struct {
	Xch           string `header:"x-custom-header"`
	Authorization string
}
