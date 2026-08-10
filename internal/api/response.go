package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const successCode = 200

type Envelope struct {
	RStatus bool   `json:"r_status"`
	RCode   int    `json:"r_code"`
	SCode   int    `json:"s_code"`
	RMsg    string `json:"r_msg,omitempty"`
	RData   any    `json:"r_data,omitempty"`
	RRows   any    `json:"r_rows,omitempty"`
	RPage   *Page  `json:"r_page,omitempty"`
}

type Page struct {
	PageNo   int   `json:"pageNo"`
	PageSize int   `json:"pageSize"`
	Records  any   `json:"records"`
	Total    int64 `json:"total"`
	TotalPage int64 `json:"totalPage"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Envelope{RStatus: true, RCode: successCode, SCode: successCode, RMsg: "操作成功", RData: data})
}

func OKRows(c *gin.Context, rows any) {
	c.JSON(http.StatusOK, Envelope{RStatus: true, RCode: successCode, SCode: successCode, RMsg: "操作成功", RRows: rows})
}

func OKMsg(c *gin.Context) {
	c.JSON(http.StatusOK, Envelope{RStatus: true, RCode: successCode, SCode: successCode, RMsg: "操作成功"})
}

func OKPage(c *gin.Context, records any, total int64, pageNo, pageSize int) {
	if pageNo <= 0 {
		pageNo = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	tp := (total + int64(pageSize) - 1) / int64(pageSize)
	c.JSON(http.StatusOK, Envelope{
		RStatus: true,
		RCode:   successCode,
		SCode:   successCode,
		RPage: &Page{
			PageNo:    pageNo,
			PageSize:  pageSize,
			Records:   records,
			Total:     total,
			TotalPage: tp,
		},
	})
}

func Fail(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, Envelope{RStatus: false, RCode: 500, SCode: 500, RData: msg})
}

func ParsePage(c *gin.Context) (pageNo, pageSize int) {
	pageNo, _ = strconv.Atoi(c.DefaultQuery("pageNum", c.DefaultQuery("pageNo", "1")))
	pageSize, _ = strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	return
}

func ParseInt64Param(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

func ParseInt64Slice(parts []string) ([]int64, error) {
	out := make([]int64, len(parts))
	for i, p := range parts {
		id, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return nil, err
		}
		out[i] = id
	}
	return out, nil
}
