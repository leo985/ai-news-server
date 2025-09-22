package utils

import (
	"net/http"
	"log"
	"github.com/gin-gonic/gin"
)

// Response 统一响应结构体
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// SuccessResponse 成功响应
func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// ErrorResponse 错误响应
func ErrorResponse(c *gin.Context, httpCode int, message string) {
	// 记录错误日志
	log.Printf("Error response: HTTP %d - %s", httpCode, message)
	
	c.JSON(httpCode, Response{
		Code:    httpCode,
		Message: message,
		Data:    nil,
	})
}

// NotFoundResponse 专门处理404错误
func NotFoundResponse(c *gin.Context, message string) {
	log.Printf("Not found: %s", message)
	c.JSON(http.StatusNotFound, Response{
		Code:    404,
		Message: message,
		Data:    nil,
	})
}

// ValidationErrorResponse 处理参数验证错误
func ValidationErrorResponse(c *gin.Context, message string) {
	log.Printf("Validation error: %s", message)
	c.JSON(http.StatusBadRequest, Response{
		Code:    400,
		Message: message,
		Data:    nil,
	})
}

// BusinessError 业务错误
type BusinessError struct {
	Code    int
	Message string
}

func (e *BusinessError) Error() string {
	return e.Message
}

// NewBusinessError 创建业务错误
func NewBusinessError(message string) *BusinessError {
	return &BusinessError{
		Code:    1000,
		Message: message,
	}
}