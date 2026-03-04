package api

import "github.com/gin-gonic/gin"

var (
	Success       = gin.H{"code": 0, "message": "成功"}
	InvalidParams = gin.H{"code": 1, "message": "请求参数错误"}
	UserExists    = gin.H{"code": 10001, "message": "用户已存在"}
)
