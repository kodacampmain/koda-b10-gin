package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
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
	// load env
	if err := godotenv.Load(); err != nil {
		log.Fatal("failed to load env")
	}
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
	var host string
	if runtime.GOOS == "windows" {
		host = "localhost"
	}
	port, err := strconv.Atoi(os.Getenv("APP_PORT"))
	if err != nil {
		log.Fatal("invalid port", port)
	}
	// fmt.Println("dburl:", os.Getenv("DB_URL"))
	srv.Run(fmt.Sprintf("%s:%d", host, port))
}
