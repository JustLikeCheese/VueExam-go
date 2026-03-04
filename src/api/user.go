package api

import (
	"exam/db"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RegisterReq struct {
	Name     string `json:"name"     binding:"required"`
	Password string `json:"password" binding:"required"`
}

type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// Register 注册用户
// @summary 用户注册接口
// @description 提交用户名和密码进行注册
// @tags 用户模块
// @accept json
// @produce json
// @param request body api.RegisterReq true "注册信息"
// @success 200 {object} api.Response "成功响应"
// @success 200 {object} api.Response "失败响应"
// @router /register [post]
func Register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, InvalidParams)
		return
	}
	_, err := db.Database.Exec("INSERT INTO users (name, password) VALUES (?, ?)", req.Name, req.Password)
	if err != nil {
		c.JSON(http.StatusOK, UserExists)
		log.Printf("Error inserting user: %s", err)
		return
	}
	c.JSON(http.StatusOK, Success)
}
