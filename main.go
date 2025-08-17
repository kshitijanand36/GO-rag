package main

import (
	"github.com/gin-gonic/gin"
	"github.com/you/go-rag/routers"
)

func main() {
	app := gin.Default()

	routers.SetupRoutes(app)
	app.Run(":8080")
}
