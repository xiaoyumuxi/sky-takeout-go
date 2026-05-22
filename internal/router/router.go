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
	database.InitRedis()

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
				authEmployee.GET("/current", employeeController.Current)
				authEmployee.POST("", employeeController.Save)
				authEmployee.POST("/add", employeeController.Save)
				authEmployee.GET("/:id", employeeController.GetByID)
				authEmployee.PUT("", employeeController.Update)
				authEmployee.PUT("/update", employeeController.Update)
				authEmployee.POST("/status/:status", employeeController.UpdateStatus)
				authEmployee.PUT("/status/:id", employeeController.ToggleStatus)
				authEmployee.DELETE("/delete/:id", employeeController.Delete)
				authEmployee.PUT("/password", employeeController.UpdatePassword)
				authEmployee.PUT("/fixpwd", employeeController.UpdatePassword)
				authEmployee.POST("/logout", employeeController.Logout)
			}
		}
	}

	return r
}
