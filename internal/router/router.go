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
	categoryRepository := repository.NewCategoryRepository(db)
	categoryService := service.NewCategoryService(categoryRepository)
	categoryController := controller.NewCategoryController(categoryService)
	dishRepository := repository.NewDishRepository(db)
	dishService := service.NewDishService(dishRepository, categoryRepository)
	dishController := controller.NewDishController(dishService)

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

			category := authAdmin.Group("/category")
			{
				category.GET("/page", categoryController.Page)
				category.GET("/list", categoryController.List)
				category.POST("", categoryController.Save)
				category.GET("/:id", categoryController.GetByID)
				category.PUT("", categoryController.Update)
				category.POST("/status/:status", categoryController.UpdateStatus)
				category.PUT("/status/:value", categoryController.UpdateStatusCompat)
				category.DELETE("", categoryController.Delete)
				category.DELETE("/:id", categoryController.Delete)
			}

			dish := authAdmin.Group("/dish")
			{
				dish.GET("/page", dishController.Page)
				dish.GET("/list", dishController.List)
				dish.POST("", dishController.Save)
				dish.GET("/:id", dishController.GetByID)
				dish.PUT("", dishController.Update)
				dish.POST("/status/:status", dishController.UpdateStatus)
				dish.PUT("/status/:value", dishController.UpdateStatusCompat)
				dish.DELETE("", dishController.Delete)
			}
		}
	}

	return r
}
