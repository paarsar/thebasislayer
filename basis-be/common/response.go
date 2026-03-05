package common

import "github.com/gin-gonic/gin"

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ResponseEnvelope struct {
	Payload interface{}   `json:"payload"`
	Error   []ErrorDetail `json:"error"`
}

func Success(c *gin.Context, payload interface{}) {
	c.JSON(200, ResponseEnvelope{
		Payload: payload,
		Error:   []ErrorDetail{},
	})
}

func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, ResponseEnvelope{
		Payload: nil,
		Error: []ErrorDetail{
			{Code: code, Message: message},
		},
	})
}
