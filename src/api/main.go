package api

import (
	"exam/db"

	"github.com/gin-gonic/gin"
)

type RegisterReq struct {
	Name     string `json:"name"     binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register 注册用户
// @Summary 用户注册接口
// @Description 提交用户名和密码进行注册
// @Tags 用户模块
// @Accept json
// @Produce json
// @Param request body api.RegisterReq true "注册信息"
// @Success 200 {object} map[string]string "{"status":"success"}"
// @Router /register [post]
func Register(c *gin.Context) {
	name := c.GetString("name")
	password := c.GetString("password")
	_, err := db.Database.Exec("INSERT INTO users (name, password) VALUES (?, ?)", name, password)
	if err != nil {
		c.JSON(500, gin.H{"status": "error", "message": "创建用户失败"})
		return
	}
	c.JSON(200, gin.H{"status": "success", "message": "用户创建成功"})
}
