package main

import (
	"exam/api"
	"exam/db"
	"log"

	"github.com/gin-gonic/gin"

	docs "exam/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title VueExam API
// @version 1.0
// @description
// @host localhost:8080
// @BasePath /api/
func main() {
	log.SetPrefix("[VueExam-go] ")
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	db.InitDatabase()
	defer db.CloseDatabase()

	docs.SwaggerInfo.BasePath = "/api/"
	router := gin.Default()
	router.SetTrustedProxies(nil)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/api/register", api.Register)
	log.Printf("Server started at: http://localhost:8080")
	err := router.Run()
	if err != nil {
		log.Fatalf("Server forced to shutdown: %s", err)
	}
}
