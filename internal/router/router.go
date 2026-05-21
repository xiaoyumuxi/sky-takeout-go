package router

import (
	"sky-takeout-go/internal/controller"
	"sky-takeout-go/internal/database"
	"sky-takeout-go/internal/middleware"
	"sky-takeout-go/internal/repository"
	"sky-takeout-go/internal/service"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	db := database.InitPostgres()

	// DTO层->Service层->Controller层，这样的三级注入的，是和请求传入的顺序反过来的，而且对应的构造函数也需要进行修改
	employeeRepository := repository.NewEmployeeRepository(db)
	employeeService := service.NewEmployeeService(employeeRepository)
	employeeController := controller.NewEmployeeController(employeeService)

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

		authAdmin := admin.Group("")
		authAdmin.Use(middleware.JWTAuth())
		{
			authEmployee := authAdmin.Group("/employee")
			{
				authEmployee.GET("/page", employeeController.Page)
				authEmployee.POST("", employeeController.Save)
			}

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
