// Package server 负责依赖装配与路由注册，是应用的组合根。
package server

import (
	"sky-takeout-go/internal/cart"
	"sky-takeout-go/internal/category"
	"sky-takeout-go/internal/common"
	"sky-takeout-go/internal/dish"
	"sky-takeout-go/internal/employee"
	"sky-takeout-go/internal/message"
	"sky-takeout-go/internal/order"
	"sky-takeout-go/internal/platform/auth"
	"sky-takeout-go/internal/platform/config"
	"sky-takeout-go/internal/platform/storage"
	"sky-takeout-go/internal/platform/web"
	"sky-takeout-go/internal/platform/ws"
	"sky-takeout-go/internal/report"
	"sky-takeout-go/internal/setmeal"
	"sky-takeout-go/internal/shop"
	"sky-takeout-go/internal/user"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Server 持有 gin 引擎与后台 WebSocket Hub。
type Server struct {
	engine *gin.Engine
	hub    *ws.Hub
}

// New 装配所有依赖并构建 HTTP 服务。
func New(cfg config.Config, db *gorm.DB, rdb *redis.Client) (*Server, error) {
	localStorage, err := storage.NewLocalStorage(cfg.UploadDir, cfg.ImageBaseURL)
	if err != nil {
		return nil, err
	}

	jwtManager := auth.NewManager(cfg.JWTSecret)
	guard := auth.NewMiddleware(jwtManager, rdb)

	hub := ws.NewHub()
	go hub.Run()

	// === Stores ===
	employeeStore := employee.NewStore(db)
	categoryStore := category.NewStore(db)
	dishStore := dish.NewStore(db)
	setmealStore := setmeal.NewStore(db)
	cartStore := cart.NewStore(db)
	userStore := user.NewStore(db)
	orderStore := order.NewStore(db)
	reportStore := report.NewStore(db)

	categoryChecker := category.NewChecker(categoryStore)

	// === Services ===
	employeeSvc := employee.NewService(employeeStore, jwtManager, rdb, cfg.EmployeeDefaultPassword)
	categorySvc := category.NewService(categoryStore)
	dishSvc := dish.NewService(dishStore, categoryChecker)
	setmealSvc := setmeal.NewService(setmealStore, categoryChecker, dishInfoAdapter{dishStore})
	cartSvc := cart.NewService(cartStore, dishCartAdapter{dishStore}, setmealCartAdapter{setmealStore})
	userSvc := user.NewService(userStore, jwtManager, rdb)
	orderSvc := order.NewService(orderStore, cartOrderAdapter{cartStore}, cartWriterAdapter{cartStore}, addressOrderAdapter{userStore}, hub)
	reportSvc := report.NewService(reportStore)
	shopSvc := shop.NewService(rdb)

	// === Handlers ===
	employeeH := employee.NewHandler(employeeSvc)
	categoryH := category.NewHandler(categorySvc)
	dishH := dish.NewHandler(dishSvc)
	setmealH := setmeal.NewHandler(setmealSvc)
	cartH := cart.NewHandler(cartSvc)
	userH := user.NewHandler(userSvc)
	orderH := order.NewHandler(orderSvc)
	reportH := report.NewHandler(reportSvc)
	shopH := shop.NewHandler(shopSvc)
	messageH := message.NewHandler()
	commonH := common.NewHandler(localStorage, localStorage.UploadDir(), cfg.MaxFileSize, cfg.AllowedExts)

	handlers := &handlers{
		employee: employeeH,
		category: categoryH,
		dish:     dishH,
		setmeal:  setmealH,
		cart:     cartH,
		user:     userH,
		order:    orderH,
		report:   reportH,
		shop:     shopH,
		message:  messageH,
		common:   commonH,
	}

	engine := buildEngine(cfg, guard, hub, handlers, localStorage.UploadDir())
	return &Server{engine: engine, hub: hub}, nil
}

// Engine 返回底层 gin 引擎。
func (s *Server) Engine() *gin.Engine { return s.engine }

// Run 启动 HTTP 服务并监听给定地址。
func (s *Server) Run(addr string) error { return s.engine.Run(addr) }

// handlers 聚合各领域 Handler，供路由注册使用。
type handlers struct {
	employee *employee.Handler
	category *category.Handler
	dish     *dish.Handler
	setmeal  *setmeal.Handler
	cart     *cart.Handler
	user     *user.Handler
	order    *order.Handler
	report   *report.Handler
	shop     *shop.Handler
	message  *message.Handler
	common   *common.Handler
}

func buildEngine(cfg config.Config, guard *auth.Middleware, hub *ws.Hub, h *handlers, uploadDir string) *gin.Engine {
	r := gin.New()
	r.Use(web.Logger())
	r.Use(gin.Recovery())
	r.Use(web.CORS(cfg.CORSOrigins))

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"code": 1, "message": "success", "data": "pong"})
	})

	// WebSocket：订单实时提醒。
	r.GET("/ws/:clientId", ws.Handler(hub))

	registerAdmin(r, guard, h)
	registerUser(r, guard, h)

	// 静态文件：上传的图片通过 /images/ 访问。
	r.Static("/images", uploadDir)
	return r
}

func registerAdmin(r *gin.Engine, guard *auth.Middleware, h *handlers) {
	admin := r.Group("/admin")

	// 免鉴权：员工登录。
	h.employee.RegisterLogin(admin.Group("/employee"))

	authed := admin.Group("")
	authed.Use(guard.Employee())
	h.employee.RegisterAdmin(authed)
	h.category.RegisterAdmin(authed)
	h.dish.RegisterAdmin(authed)
	h.setmeal.RegisterAdmin(authed)
	h.shop.RegisterAdmin(authed)
	h.order.RegisterAdmin(authed)
	h.common.RegisterAdmin(authed)
	h.report.RegisterAdmin(authed)
	h.message.RegisterAdmin(authed)
}

func registerUser(r *gin.Engine, guard *auth.Middleware, h *handlers) {
	usr := r.Group("/user")

	// 免鉴权：用户登录。
	h.user.RegisterLogin(usr.Group("/user"))

	authed := usr.Group("")
	authed.Use(guard.User())
	h.category.RegisterUser(authed)
	h.user.RegisterUser(authed)
	h.dish.RegisterUser(authed)
	h.setmeal.RegisterUser(authed)
	h.common.RegisterUser(authed)
	h.shop.RegisterUser(authed)
	h.cart.RegisterUser(authed)
	h.order.RegisterUser(authed)
}
