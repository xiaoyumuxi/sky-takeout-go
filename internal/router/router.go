package router

import (
	"sky-takeout-go/internal/config"
	"sky-takeout-go/internal/controller"
	"sky-takeout-go/internal/database"
	"sky-takeout-go/internal/middleware"
	"sky-takeout-go/internal/repository"
	"sky-takeout-go/internal/service"
	"sky-takeout-go/internal/utils/storage"
	"sky-takeout-go/internal/ws"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.New()
	r.Use(middleware.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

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
	setmealRepository := repository.NewSetmealRepository(db)
	setmealService := service.NewSetmealService(setmealRepository, categoryRepository, dishRepository)
	setmealController := controller.NewSetmealController(setmealService)
	shopService := service.NewShopService()
	shopController := controller.NewShopController(shopService)
	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	addressBookRepository := repository.NewAddressBookRepository(db)
	addressBookService := service.NewAddressBookService(addressBookRepository)
	userController := controller.NewUserController(userService, addressBookService, dishService, setmealService)
	shoppingCartRepository := repository.NewShoppingCartRepository(db)
	shoppingCartService := service.NewShoppingCartService(shoppingCartRepository, dishRepository, setmealRepository)
	shoppingCartController := controller.NewShoppingCartController(shoppingCartService)
	orderHub := ws.NewHub()
	go orderHub.Run()
	orderRepository := repository.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepository, shoppingCartRepository, addressBookRepository, dishRepository, setmealRepository, orderHub)
	orderController := controller.NewOrderController(orderService)
	reportRepository := repository.NewReportRepository(db)
	reportService := service.NewReportService(reportRepository)
	reportController := controller.NewReportController(reportService)

	localStorage := storage.NewLocalStorage(config.Cfg.UploadDir, config.Cfg.ImageBaseURL)
	commonController := controller.NewCommonController(localStorage)
	messageController := controller.NewMessageController()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"code":    1,
			"message": "success",
			"data":    "pong",
		})
	})

	// WebSocket：订单实时提醒
	r.GET("/ws/:clientId", ws.HandleWebSocket(orderHub))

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
				authEmployee.PUT("/editPassword", employeeController.UpdatePassword)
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

			setmeal := authAdmin.Group("/setmeal")
			{
				setmeal.GET("/page", setmealController.Page)
				setmeal.GET("/list", setmealController.List)
				setmeal.POST("", setmealController.Save)
				setmeal.GET("/:id", setmealController.GetByID)
				setmeal.PUT("", setmealController.Update)
				setmeal.POST("/status/:status", setmealController.UpdateStatus)
				setmeal.PUT("/status/:value", setmealController.UpdateStatusCompat)
				setmeal.DELETE("", setmealController.Delete)
			}

			shop := authAdmin.Group("/shop")
			{
				shop.GET("/status", shopController.GetStatus)
				shop.PUT("/:status", shopController.SetStatus)
			}

			order := authAdmin.Group("/order")
			{
				order.GET("/conditionSearch", orderController.Page)
				order.GET("/details/:id", orderController.GetDetail)
				order.PUT("/confirm", orderController.Confirm)
				order.PUT("/reject", orderController.Reject)
				order.PUT("/rejection", orderController.Reject)
				order.PUT("/cancel", orderController.Cancel)
				order.PUT("/delivery/:id", orderController.Delivery)
				order.PUT("/complete/:id", orderController.Complete)
				order.GET("/statistics", orderController.Statistics)
			}

			common := authAdmin.Group("/common")
			{
				common.POST("/upload", commonController.Upload)
				common.POST("/upload/base64", commonController.UploadBase64)
				common.GET("/download", commonController.Download)
			}

			workspace := authAdmin.Group("/workspace")
			{
				workspace.GET("/businessData", reportController.BusinessData)
				workspace.GET("/overviewOrders", reportController.OverviewOrders)
				workspace.GET("/overviewDishes", reportController.OverviewDishes)
				workspace.GET("/overviewSetmeals", reportController.OverviewSetmeals)
			}

			report := authAdmin.Group("/report")
			{
				report.GET("/turnoverStatistics", reportController.TurnoverStatistics)
				report.GET("/userStatistics", reportController.UserStatistics)
				report.GET("/orderStatistics", reportController.OrderStatistics)
				report.GET("/ordersStatistics", reportController.OrderStatistics)
				report.GET("/top10Statistics", reportController.Top10Statistics)
				report.GET("/top10", reportController.Top10Statistics)
				report.GET("/dataOverView", reportController.DataOverview)
				report.GET("/export", reportController.Export)

				// 经营报表 (chart/index.vue)
				report.GET("/amountCollect/:date", reportController.AmountCollect)
				report.GET("/dayCollect/:start/:end", reportController.DayCollect)
				report.GET("/hourCollect/:type/:date", reportController.HourCollect)
				report.GET("/dayAmountCollect/:type/:start/:end", reportController.DayAmountCollect)
				report.GET("/payTypeCollect/:date", reportController.PayTypeCollect)
				report.GET("/datePayTypeCollect/:start/:end", reportController.DatePayTypeCollect)
				report.GET("/privilegeCollect/:date", reportController.PrivilegeCollect)
				report.GET("/privilegeByDate/:start/:end", reportController.PrivilegeByDate)
				report.GET("/categoryCollect/:type/:date", reportController.CategoryCollect)
				report.GET("/dateCategoryCollect/:type/:start/:end", reportController.DateCategoryCollect)
				report.GET("/currentDishRank/:date", reportController.CurrentDishRank)
				report.GET("/dishRankForDate/:start/:end", reportController.DishRankForDate)
			}

			messages := authAdmin.Group("/messages")
			{
				messages.GET("/page", messageController.Page)
				messages.GET("/countUnread", messageController.CountUnread)
				messages.PUT("/batch", messageController.BatchRead)
				messages.PUT("/:id", messageController.Read)
			}
		}
	}

	user := r.Group("/user")
	{
		userUser := user.Group("/user")
		{
			userUser.POST("/login", userController.Login)
		}

		authUser := user.Group("")
		authUser.Use(middleware.UserJWTAuth())
		{
			userCategory := authUser.Group("/category")
			{
				userCategory.GET("/list", categoryController.List)
			}

			addressBook := authUser.Group("/addressBook")
			{
				addressBook.POST("", userController.SaveAddress)
				addressBook.GET("/list", userController.ListAddress)
				addressBook.GET("/default", userController.GetDefaultAddress)
				addressBook.PUT("/default", userController.SetDefaultAddress)
				addressBook.GET("/:id", userController.GetAddressByID)
				addressBook.PUT("", userController.UpdateAddress)
				addressBook.DELETE("", userController.DeleteAddress)
				addressBook.DELETE("/:id", userController.DeleteAddress)
			}

			userDish := authUser.Group("/dish")
			{
				userDish.GET("/list", userController.ListDish)
			}

			userSetmeal := authUser.Group("/setmeal")
			{
				userSetmeal.GET("/list", userController.ListSetmeal)
				userSetmeal.GET("/dish/:id", setmealController.GetByID)
			}

			userCommon := authUser.Group("/common")
			{
				userCommon.GET("/download", commonController.Download)
			}

			userShop := authUser.Group("/shop")
			{
				userShop.GET("/status", shopController.GetStatus)
				userShop.GET("/phone", shopController.GetPhone)
			}

			shoppingCart := authUser.Group("/shoppingCart")
			{
				shoppingCart.POST("", shoppingCartController.Add)
				shoppingCart.POST("/add", shoppingCartController.Add)
				shoppingCart.GET("/list", shoppingCartController.List)
				shoppingCart.DELETE("/clean", shoppingCartController.Clean)
				shoppingCart.POST("/sub", shoppingCartController.Sub)
				shoppingCart.PUT("", shoppingCartController.UpdateNumber)
				shoppingCart.DELETE("", shoppingCartController.Delete)
				shoppingCart.DELETE("/:id", shoppingCartController.Delete)
			}

			order := authUser.Group("/order")
			{
				order.POST("/submit", orderController.Submit)
				order.POST("/payment", orderController.Payment)
				order.PUT("/payment", orderController.PaymentCompat)
				order.GET("/list", orderController.UserList)
				order.GET("/userPage", orderController.UserList)
				order.GET("/historyOrders", orderController.UserList)
				order.GET("/orderDetail/:id", orderController.UserDetail)
				order.PUT("/cancel", orderController.UserCancel)
				order.PUT("/cancel/:id", orderController.UserCancelByID)
				order.POST("/remind", orderController.Remind)
				order.GET("/reminder/:id", orderController.RemindByID)
				order.POST("/again", orderController.Again)
				order.POST("/repetition/:id", orderController.AgainByID)
			}
		}
	}

	// 静态文件 serving：上传的图片通过 /images/ 访问
	r.Static("/images", config.Cfg.UploadDir)

	return r
}
