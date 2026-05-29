package web

import (
	"encoding/json"
	"strconv"
	"strings"
)

// 前端在不同接口里对同一字段有时发字符串、有时发数字（如 "1" 与 1）。
// 下面的 Flex* 类型在 JSON 反序列化层吸收这种差异，避免 service 层使用 interface{}。

// FlexInt64 可从 JSON 字符串或数字解析为 int64。空串/null 解析为 0。
type FlexInt64 int64

func (f *FlexInt64) UnmarshalJSON(data []byte) error {
	s := trimJSON(data)
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		// 容忍 "12.0" 这类浮点写法。
		fl, ferr := strconv.ParseFloat(s, 64)
		if ferr != nil {
			return err
		}
		n = int64(fl)
	}
	*f = FlexInt64(n)
	return nil
}

// Int64 返回底层 int64 值。
func (f FlexInt64) Int64() int64 { return int64(f) }

// FlexInt 可从 JSON 字符串或数字解析为 int。
type FlexInt int

func (f *FlexInt) UnmarshalJSON(data []byte) error {
	var v FlexInt64
	if err := v.UnmarshalJSON(data); err != nil {
		return err
	}
	*f = FlexInt(v)
	return nil
}

// Int 返回底层 int 值。
func (f FlexInt) Int() int { return int(f) }

// FlexFloat 可从 JSON 字符串或数字解析为 float64。
type FlexFloat float64

func (f *FlexFloat) UnmarshalJSON(data []byte) error {
	s := trimJSON(data)
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	*f = FlexFloat(v)
	return nil
}

// Float64 返回底层 float64 值。
func (f FlexFloat) Float64() float64 { return float64(f) }

// FlexString 可从 JSON 字符串或数字解析为 string（数字转为其文本）。
type FlexString string

func (f *FlexString) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "null" {
		*f = ""
		return nil
	}
	// 带引号则按字符串解；否则按原始 token（数字）。
	if strings.HasPrefix(s, "\"") {
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return err
		}
		*f = FlexString(strings.TrimSpace(str))
		return nil
	}
	*f = FlexString(s)
	return nil
}

// String 返回底层字符串值。
func (f FlexString) String() string { return string(f) }

// trimJSON 去掉 JSON 数字/字符串两侧的引号与空白，返回裸文本。
func trimJSON(data []byte) string {
	s := strings.TrimSpace(string(data))
	s = strings.Trim(s, "\"")
	return strings.TrimSpace(s)
}
