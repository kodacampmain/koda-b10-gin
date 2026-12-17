package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/kodacampmain/koda-b10-gin/internal/config"
	"github.com/kodacampmain/koda-b10-gin/internal/router"
)

// type MoviesResponse struct {
// 	BaseResponse
// 	Data []Movies
// }

// type User struct {}
// var users = []User{}

func main() {
	// inisialisasi server
	srv := gin.Default()
	// inisialisasi db
	pool, err := config.DbConn()
	if err != nil {
		log.Println(err.Error())
		return
	}
	log.Println("Database Connected")
	defer pool.Close()

	router.InitRouter(srv, pool)
	// jalankan
	srv.Run("localhost:9000")
}
