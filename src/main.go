package main

import (
	"exam/api"
	"exam/db"
	"exam/docs"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

// @title VueExam API
// @version 1.0
// @description VueExam 后端 API 服务
// @contact.name API Support
// @contact.email 854675824@qq.com
// @BasePath /api/
func main() {
	log.SetPrefix("[VueExam-go] ")
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	db.InitDatabase()
	defer db.CloseDatabase()

	host := getEnv("SERVER_HOST", "localhost")
	port := getEnv("SERVER_PORT", "8080")
	scheme := getEnv("SERVER_SCHEME", "http")
	addr := fmt.Sprintf("%s:%s", host, port)
	baseURL := fmt.Sprintf("http://%s", addr)

	docs.SwaggerInfo.BasePath = "/api/"
	docs.SwaggerInfo.Host = fmt.Sprintf("%s:%s", host, port)
	docs.SwaggerInfo.Schemes = []string{scheme}

	router := gin.Default()
	router.SetTrustedProxies(nil)
	router.GET("/api/doc", docs.ScalarDocs)
	router.GET("/api/doc.json", docs.ScalarDocsFiles)
	router.POST("/api/register", api.Register)
	log.Printf("📚 API Documentation: %s/api/doc", baseURL)
	log.Printf("🚀 Server started at: %s", baseURL)
	err := router.Run()
	if err != nil {
		log.Fatalf("❌ Server forced to shutdown: %s", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
