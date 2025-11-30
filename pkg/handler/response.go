package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type errorResponse struct {
	Message string `json:"message"`
}

func newErrorResponse(c *gin.Context, code int, msg string) {
	logrus.Error(msg)
	c.AbortWithStatusJSON(code, errorResponse{msg})
}
