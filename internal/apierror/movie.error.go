package apierror

import "net/http"

func GetMovieError(err error) (code int, msg string) {
	return http.StatusInternalServerError, "internal server error"
}
