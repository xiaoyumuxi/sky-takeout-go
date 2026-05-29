package report

import "github.com/gin-gonic/gin"

// RegisterAdmin 注册管理端工作台与数据统计路由。
func (h *Handler) RegisterAdmin(authed *gin.RouterGroup) {
	workspace := authed.Group("/workspace")
	workspace.GET("/businessData", h.BusinessData)
	workspace.GET("/overviewOrders", h.OverviewOrders)
	workspace.GET("/overviewDishes", h.OverviewDishes)
	workspace.GET("/overviewSetmeals", h.OverviewSetmeals)

	r := authed.Group("/report")
	r.GET("/turnoverStatistics", h.TurnoverStatistics)
	r.GET("/userStatistics", h.UserStatistics)
	r.GET("/orderStatistics", h.OrderStatistics)
	r.GET("/ordersStatistics", h.OrderStatistics)
	r.GET("/top10Statistics", h.Top10Statistics)
	r.GET("/top10", h.Top10Statistics)
	r.GET("/dataOverView", h.DataOverview)
	r.GET("/export", h.Export)

	// 经营报表 (chart/index.vue)
	r.GET("/amountCollect/:date", h.AmountCollect)
	r.GET("/dayCollect/:start/:end", h.DayCollect)
	r.GET("/hourCollect/:type/:date", h.HourCollect)
	r.GET("/dayAmountCollect/:type/:start/:end", h.DayAmountCollect)
	r.GET("/payTypeCollect/:date", h.PayTypeCollect)
	r.GET("/datePayTypeCollect/:start/:end", h.DatePayTypeCollect)
	r.GET("/privilegeCollect/:date", h.PrivilegeCollect)
	r.GET("/privilegeByDate/:start/:end", h.PrivilegeByDate)
	r.GET("/categoryCollect/:type/:date", h.CategoryCollect)
	r.GET("/dateCategoryCollect/:type/:start/:end", h.DateCategoryCollect)
	r.GET("/currentDishRank/:date", h.CurrentDishRank)
	r.GET("/dishRankForDate/:start/:end", h.DishRankForDate)
}
