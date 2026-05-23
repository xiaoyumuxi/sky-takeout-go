package controller

import (
	"fmt"
	"sky-takeout-go/internal/service"
	"sky-takeout-go/internal/utils/response"
	"time"

	"github.com/gin-gonic/gin"
)

type ReportController struct {
	reportService *service.ReportService
}

func NewReportController(reportService *service.ReportService) *ReportController {
	return &ReportController{
		reportService: reportService,
	}
}

// === Workspace (工作台/看板) ===

func (rc *ReportController) BusinessData(c *gin.Context) {
	data, err := rc.reportService.GetBusinessData()
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, data)
}

func (rc *ReportController) OverviewOrders(c *gin.Context) {
	data, err := rc.reportService.GetOrderOverview()
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, data)
}

func (rc *ReportController) OverviewDishes(c *gin.Context) {
	data, err := rc.reportService.GetDishOverview()
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, data)
}

func (rc *ReportController) OverviewSetmeals(c *gin.Context) {
	data, err := rc.reportService.GetSetmealOverview()
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, data)
}

// === Report (数据统计) ===

func (rc *ReportController) TurnoverStatistics(c *gin.Context) {
	begin := c.Query("begin")
	end := c.Query("end")

	if begin == "" || end == "" {
		response.Error(c, "开始日期和结束日期不能为空")
		return
	}

	data, err := rc.reportService.GetTurnoverReport(begin, end)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, data)
}

func (rc *ReportController) UserStatistics(c *gin.Context) {
	begin := c.Query("begin")
	end := c.Query("end")

	if begin == "" || end == "" {
		response.Error(c, "开始日期和结束日期不能为空")
		return
	}

	data, err := rc.reportService.GetUserReport(begin, end)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, data)
}

func (rc *ReportController) OrderStatistics(c *gin.Context) {
	begin := c.Query("begin")
	end := c.Query("end")

	if begin == "" || end == "" {
		response.Error(c, "开始日期和结束日期不能为空")
		return
	}

	data, err := rc.reportService.GetOrderReport(begin, end)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, data)
}

func (rc *ReportController) Top10Statistics(c *gin.Context) {
	begin := c.Query("begin")
	end := c.Query("end")

	if begin == "" || end == "" {
		response.Error(c, "开始日期和结束日期不能为空")
		return
	}

	data, err := rc.reportService.GetTop10Report(begin, end)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, data)
}

func (rc *ReportController) Export(c *gin.Context) {
	f, err := rc.reportService.ExportExcel()
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		response.Error(c, "生成Excel失败")
		return
	}

	filename := fmt.Sprintf("运营数据报表_%s.xlsx", time.Now().Format("20060102"))
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}
