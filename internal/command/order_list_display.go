package command

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const orderListHeader = "序号|订单编号|订单类型|取件地 → 送达地|距离|支付金额|订单状态|创建时间|完单时间"

var orderListZone = time.FixedZone("CST", 8*60*60)

// formatOrderList 与 MCP 服务侧保持一致：把订单字段转为中文字段，并补充展示标题、Markdown 表格与翻页提示。
func formatOrderList(result map[string]interface{}, pageIndex int) {
	if result == nil || fmt.Sprint(result["code"]) != "1" {
		return
	}
	body, ok := result["body"].(map[string]interface{})
	if !ok {
		return
	}
	ordersRaw, ok := body["orderList"].([]interface{})
	if !ok {
		return
	}
	if len(ordersRaw) == 0 {
		if pageIndex == 1 {
			body["pageHint"] = "未查到符合条件的订单。"
		} else {
			body["pageHint"] = "没有更多符合条件的订单了。"
		}
		return
	}

	queryYear := orderListInt(body["queryYear"])
	title := ""
	if queryYear > 0 {
		if pageIndex > 1 && orderListInt(body["yearPageIndex"]) == 1 {
			title = fmt.Sprintf("已切换至 %d 年 · ", queryYear)
		} else {
			title = fmt.Sprintf("查询年份 %d 年 · ", queryYear)
		}
	}
	body["displayTitle"] = fmt.Sprintf("%s第 %d 页 · 本页 %d 单", title, pageIndex, len(ordersRaw))

	year := time.Now().In(orderListZone).Year()
	rows := make([]string, len(ordersRaw))
	for i, item := range ordersRaw {
		order, _ := item.(map[string]interface{})
		row := chineseOrder(order)
		ordersRaw[i] = row
		rows[i] = orderListTableRow(row, i+1, year)
	}
	body["orderList"] = ordersRaw
	body["displayTable"] = "|" + orderListHeader + "|\n|---|---|---|---|---|---|---|---|---|\n" + strings.Join(rows, "\n")
	body["pageHint"] = orderListPageHint(body, queryYear)
}

func chineseOrder(order map[string]interface{}) map[string]interface{} {
	display := map[string]interface{}{}
	if order == nil {
		return display
	}
	put := func(key string, value interface{}) {
		if text, ok := value.(string); ok && strings.TrimSpace(text) != "" {
			display[key] = text
		}
	}
	put("订单编号", order["orderCode"])
	put("订单类型", order["sendTypeName"])
	put("订单状态", order["statusTxt"])
	put("支付金额", order["payAmount"])
	put("物品类型", order["goodsType"])
	put("配送距离", order["distance"])
	put("寄件人", order["senderName"])
	put("寄件人电话", order["userPhone"])
	put("取件地址", order["startAddress"])
	put("收件人", order["receiverName"])
	put("收件人电话", order["receiverPhone"])
	put("收件地址", order["endAddress"])
	put("预约类型", order["subscribeTypeName"])
	put("预约时间", order["subscribeTime"])
	put("创建时间", order["addTime"])
	put("支付时间", order["payTime"])
	if order["statusTxt"] == "已完成" {
		put("完成时间", order["finishTime"])
	}
	return display
}

func orderListTableRow(row map[string]interface{}, index int, year int) string {
	status := orderListString(row["订单状态"])
	end := ""
	if status == "已完成" {
		end = orderListString(row["完成时间"])
	}
	route := orderListPlace(orderListString(row["取件地址"])) + " → " + orderListPlace(orderListString(row["收件地址"]))
	cells := []string{
		strconv.Itoa(index),
		orderListCell(orderListString(row["订单编号"])),
		orderListCell(orderListString(row["订单类型"])),
		route,
		orderListCell(orderListString(row["配送距离"])),
		orderListCell(orderListString(row["支付金额"])),
		orderListCell(status),
		orderListTime(orderListString(row["创建时间"]), year),
		orderListTime(end, year),
	}
	return "|" + strings.Join(cells, "|") + "|"
}

func orderListPageHint(body map[string]interface{}, queryYear int) string {
	if orderListBool(body["pageLimitReached"]) {
		return "已达到本次查询的翻页上限。"
	}
	if value, ok := body["hasMore"].(bool); ok && !value {
		return "当前查询范围内的订单已全部展示。"
	}
	nextYear := orderListInt(body["nextQueryYear"])
	if !orderListBool(body["hasMore"]) || orderListInt(body["nextPageIndex"]) <= 0 ||
		nextYear <= 0 || orderListInt(body["nextYearPageIndex"]) <= 0 {
		return "本次结果缺少翻页信息。回复「重新查询」可从第一页开始。"
	}
	if orderListBool(body["willCrossYear"]) && nextYear < queryYear {
		return fmt.Sprintf("本次查询中，%d 年的订单已展示完毕。回复「继续」或「下一页」可尝试查询 %d 年的订单。", queryYear, nextYear)
	}
	return "回复「继续」或「下一页」可尝试查询下一页。"
}

func orderListTime(value string, year int) string {
	if value == "" {
		return "—"
	}
	date, err := time.Parse("2006-01-02 15:04:05", value)
	if err != nil {
		return "—"
	}
	if date.Year() == year {
		return date.Format("01-02 15:04")
	}
	return date.Format("2006-01-02 15:04")
}

func orderListPlace(address string) string {
	if strings.TrimSpace(address) == "" {
		return "—"
	}
	// OpenAPI 将楼栋、门牌等地址补充信息放在末尾的中文括号内。
	extra := strings.LastIndex(address, "（")
	name := address
	if extra > 0 && strings.HasSuffix(address, "）") {
		name = address[:extra]
	}
	return orderListCell(name)
}

func orderListCell(value string) string {
	if strings.TrimSpace(value) == "" {
		return "—"
	}
	s := strings.TrimSpace(value)
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "[", "\\[")
	s = strings.ReplaceAll(s, "]", "\\]")
	s = strings.ReplaceAll(s, "*", "\\*")
	return s
}

func orderListString(value interface{}) string {
	text, _ := value.(string)
	return text
}

func orderListInt(value interface{}) int {
	switch v := value.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err == nil {
			return n
		}
	}
	return 0
}

func orderListBool(value interface{}) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(strings.TrimSpace(v), "true")
	case float64:
		return v != 0
	}
	return false
}
