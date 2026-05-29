package report

import (
	"fmt"
	"strconv"
	"time"

	"sky-takeout-go/internal/platform/web"

	"github.com/gin-gonic/gin"
)

// Handler 处理数据统计相关 HTTP 请求。
type Handler struct {
	svc *Service
}

// NewHandler 创建报表 Handler。
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// === Workspace ===

func (h *Handler) BusinessData(c *gin.Context) {
	h.respond(c, func() (any, error) { return h.svc.BusinessData(c.Request.Context()) })
}

func (h *Handler) OverviewOrders(c *gin.Context) {
	h.respond(c, func() (any, error) { return h.svc.OrderOverview(c.Request.Context()) })
}

func (h *Handler) OverviewDishes(c *gin.Context) {
	h.respond(c, func() (any, error) { return h.svc.DishOverview(c.Request.Context()) })
}

func (h *Handler) OverviewSetmeals(c *gin.Context) {
	h.respond(c, func() (any, error) { return h.svc.SetmealOverview(c.Request.Context()) })
}

func (h *Handler) DataOverview(c *gin.Context) { h.BusinessData(c) }

// === Report ===

func (h *Handler) TurnoverStatistics(c *gin.Context) {
	begin, end, ok := beginEnd(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.TurnoverReport(c.Request.Context(), begin, end) })
}

func (h *Handler) UserStatistics(c *gin.Context) {
	begin, end, ok := beginEnd(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.UserReport(c.Request.Context(), begin, end) })
}

func (h *Handler) OrderStatistics(c *gin.Context) {
	begin, end, ok := beginEnd(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.OrderReport(c.Request.Context(), begin, end) })
}

func (h *Handler) Top10Statistics(c *gin.Context) {
	begin, end, ok := beginEnd(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.Top10Report(c.Request.Context(), begin, end) })
}

// === Chart ===

func (h *Handler) AmountCollect(c *gin.Context) {
	date, ok := dateParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.AmountCollect(c.Request.Context(), date) })
}

func (h *Handler) DayCollect(c *gin.Context) {
	start, end, ok := startEndParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.DayCollect(c.Request.Context(), start, end) })
}

func (h *Handler) HourCollect(c *gin.Context) {
	dataType, ok := typeParam(c)
	if !ok {
		return
	}
	date, ok := dateParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.HourCollect(c.Request.Context(), dataType, date) })
}

func (h *Handler) DayAmountCollect(c *gin.Context) {
	dataType, ok := typeParam(c)
	if !ok {
		return
	}
	start, end, ok := startEndParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.DayAmountCollect(c.Request.Context(), dataType, start, end) })
}

func (h *Handler) PayTypeCollect(c *gin.Context) {
	date, ok := dateParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.PayTypeCollect(c.Request.Context(), date) })
}

func (h *Handler) DatePayTypeCollect(c *gin.Context) {
	start, end, ok := startEndParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.DatePayTypeCollect(c.Request.Context(), start, end) })
}

func (h *Handler) PrivilegeCollect(c *gin.Context) {
	date, ok := dateParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.PrivilegeCollect(c.Request.Context(), date) })
}

func (h *Handler) PrivilegeByDate(c *gin.Context) {
	start, end, ok := startEndParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.PrivilegeByDate(c.Request.Context(), start, end) })
}

func (h *Handler) CategoryCollect(c *gin.Context) {
	dataType, ok := typeParam(c)
	if !ok {
		return
	}
	date, ok := dateParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.CategoryCollect(c.Request.Context(), dataType, date) })
}

func (h *Handler) DateCategoryCollect(c *gin.Context) {
	dataType, ok := typeParam(c)
	if !ok {
		return
	}
	start, end, ok := startEndParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.DateCategoryCollect(c.Request.Context(), dataType, start, end) })
}

func (h *Handler) CurrentDishRank(c *gin.Context) {
	date, ok := dateParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.CurrentDishRank(c.Request.Context(), date) })
}

func (h *Handler) DishRankForDate(c *gin.Context) {
	start, end, ok := startEndParam(c)
	if !ok {
		return
	}
	h.respond(c, func() (any, error) { return h.svc.DishRankForDate(c.Request.Context(), start, end) })
}

func (h *Handler) Export(c *gin.Context) {
	f, err := h.svc.ExportExcel(c.Request.Context())
	if err != nil {
		web.Fail(c, err)
		return
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		web.FailMsg(c, "生成Excel失败")
		return
	}
	filename := fmt.Sprintf("运营数据报表_%s.xlsx", time.Now().Format("20060102"))
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

// respond 执行查询并统一返回，减少各 handler 的重复样板。
func (h *Handler) respond(c *gin.Context, fn func() (any, error)) {
	data, err := fn()
	if err != nil {
		web.Fail(c, err)
		return
	}
	web.Success(c, data)
}

func beginEnd(c *gin.Context) (string, string, bool) {
	begin := c.Query("begin")
	end := c.Query("end")
	if begin == "" || end == "" {
		web.FailMsg(c, "开始日期和结束日期不能为空")
		return "", "", false
	}
	return begin, end, true
}

func dateParam(c *gin.Context) (string, bool) {
	date := c.Param("date")
	if date == "" {
		web.FailMsg(c, "日期不能为空")
		return "", false
	}
	return date, true
}

func startEndParam(c *gin.Context) (string, string, bool) {
	start := c.Param("start")
	end := c.Param("end")
	if start == "" || end == "" {
		web.FailMsg(c, "开始日期和结束日期不能为空")
		return "", "", false
	}
	return start, end, true
}

func typeParam(c *gin.Context) (int, bool) {
	dataType, err := strconv.Atoi(c.Param("type"))
	if err != nil {
		web.FailMsg(c, "类型参数错误")
		return 0, false
	}
	return dataType, true
}
