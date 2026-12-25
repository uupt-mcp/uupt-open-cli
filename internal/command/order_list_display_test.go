package command

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"
)

func toOrderListResult(t *testing.T, raw string) map[string]interface{} {
	t.Helper()
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}
	return result
}

func TestFormatOrderListTitleTableAndHint(t *testing.T) {
	currentYear := strconv.Itoa(time.Now().In(orderListZone).Year())
	raw := `{"code":"1","body":{"pageIndex":1,"pageSize":20,"queryYear":` + currentYear + `,"yearPageIndex":1,
		"hasMore":true,"willCrossYear":false,"pageLimitReached":false,
		"nextPageIndex":2,"nextQueryYear":` + currentYear + `,"nextYearPageIndex":2,
		"orderList":[
			{"orderCode":"A1","sendTypeName":"帮我送","statusTxt":"已完成","payAmount":"¥12.30","goodsType":"文件",
			 "distance":"3.20公里","senderName":"寄件甲","userPhone":"13000000001",
			 "startAddress":"测试广场北门（A座1203室）","receiverName":"收件乙","receiverPhone":"13000000002",
			 "endAddress":"示例路1号|南门","subscribeTypeName":"预约","subscribeTime":"2026-01-01 11:10:00",
			 "addTime":"2025-12-31 23:59:45","payTime":"2026-01-01 00:00:00","finishTime":"2026-01-01 11:30:12"},
			{"orderCode":"A2","statusTxt":"已取消","payAmount":"未支付","distance":"850.00米",
			 "finishTime":"2026-02-03 04:05:06","startAddress":"  ","goodsType":""}
		]}}`
	result := toOrderListResult(t, raw)
	formatOrderList(result, 1)
	body := result["body"].(map[string]interface{})

	if got := body["displayTitle"]; got != "查询年份 "+currentYear+" 年 · 第 1 页 · 本页 2 单" {
		t.Fatalf("displayTitle 不匹配: %v", got)
	}
	if got := body["pageHint"]; got != "回复「继续」或「下一页」可尝试查询下一页。" {
		t.Fatalf("pageHint 不匹配: %v", got)
	}

	orders := body["orderList"].([]interface{})
	first := orders[0].(map[string]interface{})
	if len(first) != 17 {
		t.Fatalf("应返回17个中文字段，实际 %d: %v", len(first), first)
	}
	if first["订单编号"] != "A1" || first["取件地址"] != "测试广场北门（A座1203室）" || first["完成时间"] != "2026-01-01 11:30:12" {
		t.Fatalf("中文字段值不正确: %v", first)
	}
	second := orders[1].(map[string]interface{})
	if len(second) != 4 {
		t.Fatalf("非已完成订单不应返回完成时间等字段: %v", second)
	}

	table := body["displayTable"].(string)
	lines := strings.Split(table, "\n")
	if len(lines) != 4 {
		t.Fatalf("表格行数不正确: %d\n%s", len(lines), table)
	}
	if !strings.Contains(table, "|1|A1|帮我送|测试广场北门 → 示例路1号\\|南门|3.20公里|¥12.30|已完成|") {
		t.Fatalf("第一行表格不正确: %s", table)
	}
	if !strings.Contains(table, "|2|A2|—|— → —|850.00米|未支付|已取消|—|—|") {
		t.Fatalf("第二行表格不正确: %s", table)
	}
	if strings.Contains(table, "寄件甲") || strings.Contains(table, "1203室") || strings.Contains(table, "支付时间") {
		t.Fatalf("表格不应包含详细信息: %s", table)
	}
}

func TestFormatOrderListCrossYearAndLimit(t *testing.T) {
	// 跨年下一页：已切换至往年
	result := toOrderListResult(t, `{"code":1,"body":{"pageIndex":2,"queryYear":2026,"yearPageIndex":1,
		"hasMore":false,"pageLimitReached":true,"orderList":[{"orderCode":"A02"}]}}`)
	formatOrderList(result, 2)
	body := result["body"].(map[string]interface{})
	if body["displayTitle"] != "已切换至 2026 年 · 第 2 页 · 本页 1 单" {
		t.Fatalf("displayTitle 不匹配: %v", body["displayTitle"])
	}
	if body["pageHint"] != "已达到本次查询的翻页上限。" {
		t.Fatalf("pageHint 不匹配: %v", body["pageHint"])
	}

	// willCrossYear：提示尝试往年
	result = toOrderListResult(t, `{"code":1,"body":{"pageIndex":2,"queryYear":2026,"yearPageIndex":2,
		"hasMore":true,"willCrossYear":true,"nextPageIndex":3,"nextQueryYear":2025,"nextYearPageIndex":1,
		"orderList":[{"orderCode":"A01"}]}}`)
	formatOrderList(result, 2)
	body = result["body"].(map[string]interface{})
	if body["pageHint"] != "本次查询中，2026 年的订单已展示完毕。回复「继续」或「下一页」可尝试查询 2025 年的订单。" {
		t.Fatalf("跨年提示不匹配: %v", body["pageHint"])
	}

	// hasMore=false：全部展示
	result = toOrderListResult(t, `{"code":1,"body":{"pageIndex":1,"queryYear":2026,"yearPageIndex":1,
		"hasMore":false,"willCrossYear":false,"orderList":[{"orderCode":"A01"}]}}`)
	formatOrderList(result, 1)
	body = result["body"].(map[string]interface{})
	if body["pageHint"] != "当前查询范围内的订单已全部展示。" {
		t.Fatalf("无更多提示不匹配: %v", body["pageHint"])
	}

	// 缺少翻页信息
	result = toOrderListResult(t, `{"code":1,"body":{"hasMore":true,"nextPageIndex":2,
		"orderList":[{"orderCode":"A01","money":"18.50","statusTxt":"已完成"}]}}`)
	formatOrderList(result, 1)
	body = result["body"].(map[string]interface{})
	if body["displayTitle"] != "第 1 页 · 本页 1 单" {
		t.Fatalf("displayTitle 不匹配: %v", body["displayTitle"])
	}
	if body["pageHint"] != "本次结果缺少翻页信息。回复「重新查询」可从第一页开始。" {
		t.Fatalf("缺翻页信息提示不匹配: %v", body["pageHint"])
	}
	row := body["orderList"].([]interface{})[0].(map[string]interface{})
	if _, ok := row["支付金额"]; ok || len(row) != 2 {
		t.Fatalf("缺失支付金额不应回退为订单总额: %v", row)
	}
}

func TestFormatOrderListEmptyAndErrors(t *testing.T) {
	result := toOrderListResult(t, `{"code":1,"body":{"orderList":[],"hasMore":false}}`)
	formatOrderList(result, 1)
	body := result["body"].(map[string]interface{})
	if body["pageHint"] != "未查到符合条件的订单。" {
		t.Fatalf("首页空列表提示不正确: %v", body["pageHint"])
	}
	if _, ok := body["displayTable"]; ok {
		t.Fatalf("空列表不应输出表格")
	}

	result = toOrderListResult(t, `{"code":1,"body":{"orderList":[],"hasMore":false}}`)
	formatOrderList(result, 2)
	body = result["body"].(map[string]interface{})
	if body["pageHint"] != "没有更多符合条件的订单了。" {
		t.Fatalf("非首页空列表提示不正确: %v", body["pageHint"])
	}

	// 非成功响应保持原样
	result = toOrderListResult(t, `{"code":"88000114","msg":"限流提示","body":{"orderList":[{"orderCode":"example"}]}}`)
	formatOrderList(result, 1)
	body = result["body"].(map[string]interface{})
	if _, ok := body["displayTable"]; ok {
		t.Fatalf("失败响应不应追加展示字段")
	}
}

func TestOrderListTableRowOnlyShowsFinishTimeForCompleted(t *testing.T) {
	row := map[string]interface{}{
		"订单编号": "A1",
		"订单类型": "帮我送",
		"取件地址": "国贸中心（A座1203室）",
		"收件地址": "测试路\n北门",
		"创建时间": "2025-12-31 23:55:57",
		"完成时间": "2026-01-01 00:32:35",
		"订单状态": "已完成",
	}
	if got := orderListTableRow(row, 1, 2026); got != "|1|A1|帮我送|国贸中心 → 测试路 北门|—|—|已完成|2025-12-31 23:55|01-01 00:32|" {
		t.Fatalf("tableRow 不匹配: %s", got)
	}
	row["订单状态"] = "已取消"
	if got := orderListTableRow(row, 2, 2026); !strings.HasSuffix(got, "|已取消|2025-12-31 23:55|—|") {
		t.Fatalf("非已完成不应显示完成时间: %s", got)
	}
	row["订单状态"] = "配送中"
	if got := orderListTableRow(row, 3, 2026); !strings.HasSuffix(got, "|配送中|2025-12-31 23:55|—|") {
		t.Fatalf("配送中不应显示完成时间: %s", got)
	}
}
