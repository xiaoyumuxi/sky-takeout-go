package router

import (
	"sky-takeout-go/internal/controller"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 心跳检测服务器没死就可以ping通
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"code": 1,
			"msg":  "success",
			"data": "pong",
		})
	})

	employeeController := controller.NewEmployeeController() // 将对应employee部分的逻辑注入进去

	admin := r.Group("/admin")
	{
		// 这里的{}不是特殊的写法而是一个普通的代码块，可以移除的，只不过更好组织代码
		employee := admin.Group("/employee")
		{
			employee.POST("/login", employeeController.Login)
		}
	}

	return r
}
