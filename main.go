package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.SetTrustedProxies(nil)
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "Fuck You", nil)
	})
	r.Run()
}
