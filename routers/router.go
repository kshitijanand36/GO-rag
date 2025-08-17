package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/you/go-rag/get_data"
)

func SetupRoutes(engine *gin.Engine) {
	engine.GET("/ping", get_data.GetData)
}
