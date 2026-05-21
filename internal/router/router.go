package router

import (
	"sky-takeout-go/internal/controller"
	"sky-takeout-go/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	employeeController := controller.NewEmployeeController()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"code":    1,
			"message": "success",
			"data":    "pong",
		})
	})

	admin := r.Group("/admin")
	{
		employee := admin.Group("/employee")
		{
			employee.POST("/login", employeeController.Login)
		}

		// 下面这个分组需要登录后才能访问
		authAdmin := admin.Group("")
		authAdmin.Use(middleware.JWTAuth())
		{
			authAdmin.GET("/test", func(c *gin.Context) {
				employeeID, _ := c.Get("employeeId")
				username, _ := c.Get("username")

				c.JSON(200, gin.H{
					"code":       1,
					"message":    "success",
					"employeeId": employeeID,
					"username":   username,
				})
			})
		}
	}

	return r
}
