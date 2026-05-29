package web

// Page 分页结果，对应原版前端约定的 {total, records} 结构。
type Page struct {
	Total   int64 `json:"total"`
	Records any   `json:"records"`
}

// NewPage 构造分页结果。records 应为切片；为 nil 时仍保留字段以兼容前端。
func NewPage(total int64, records any) *Page {
	return &Page{Total: total, Records: records}
}

// NormalizePage 规整分页参数：页码缺省为 1，每页条数缺省为 10。
func NormalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	return page, pageSize
}
