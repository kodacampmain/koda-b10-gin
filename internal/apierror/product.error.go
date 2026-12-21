package apierror

import "errors"

var ProductError = map[string]error{
	"ProductNotFound": errors.New("product not found"),
}

var ErrNoProduct = errors.New("product not found")
