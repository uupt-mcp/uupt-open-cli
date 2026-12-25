package api

import (
	"uupt-open-cli/internal/config"
)

// OrderPrice 订单询价
func OrderPrice(cfg *config.Config, fromAddress string, toAddress string, city string, orderType string) (map[string]interface{}, error) {
	isHelp := orderType == "help"

	sendType := "SEND"
	if isHelp {
		sendType = "HELP"
	}

	bizParams := map[string]interface{}{
		"fromAddress":    fromAddress,
		"toAddress":      toAddress,
		"sendType":       sendType,
		"cityName":       city,
		"specialChannel": 5,
	}

	if isHelp {
		bizParams["goodsType"] = "ALLHELP"
	}

	return AuthorizedRequest(cfg, "/openapi/v3/order/orderPrice", bizParams)
}

// CreateOrder 创建订单
func CreateOrder(cfg *config.Config, priceToken string, receiverPhone string, channel string, note string) (map[string]interface{}, error) {
	specialChannel := 5
	if channel == "wechat" {
		specialChannel = 6
	}
	bizParams := map[string]interface{}{
		"priceToken":     priceToken,
		"receiver_phone": receiverPhone,
		"pushType":       "OPEN_ORDER",
		"payType":        "BALANCE_PAY",
		"specialChannel": specialChannel,
		"specialType":    "NOT_NEED_WARM",
	}

	if note != "" {
		bizParams["note"] = note
	}

	return AuthorizedRequest(cfg, "/openapi/v3/order/addOrder", bizParams)
}

// OrderDetail 查询订单详情
func OrderDetail(cfg *config.Config, orderCode string) (map[string]interface{}, error) {
	bizParams := map[string]interface{}{
		"order_code": orderCode,
	}

	return AuthorizedRequest(cfg, "/openapi/v3/order/orderDetail", bizParams)
}

// CancelOrder 取消订单
func CancelOrder(cfg *config.Config, orderCode string, reason string) (map[string]interface{}, error) {
	bizParams := map[string]interface{}{
		"order_code": orderCode,
	}
	if reason != "" {
		bizParams["reason"] = reason
	}

	return AuthorizedRequest(cfg, "/openapi/v3/order/cancelOrder", bizParams)
}

// OrderList 查询当前授权用户的订单列表
// selectType: 1=收件人电话，4=收货地址；queryYear/yearPageIndex 为跨年翻页参数
func OrderList(cfg *config.Config, pageIndex int, selectType int, selectNote string, queryYear int, yearPageIndex int) (map[string]interface{}, error) {
	bizParams := map[string]interface{}{
		"pageIndex": pageIndex,
	}
	if selectType > 0 {
		bizParams["selectType"] = selectType
	}
	if selectNote != "" {
		bizParams["selectNote"] = selectNote
	}
	if queryYear > 0 {
		bizParams["queryYear"] = queryYear
	}
	if yearPageIndex > 0 {
		bizParams["yearPageIndex"] = yearPageIndex
	}

	return AuthorizedRequest(cfg, "/openapiext/v3/mcp/orderList", bizParams)
}
