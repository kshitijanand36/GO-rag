package get_data

import "github.com/gin-gonic/gin"

func GetData(ctx *gin.Context) {

	ctx.JSON(200, &Response{
		Value: "hello world",
	})
}
