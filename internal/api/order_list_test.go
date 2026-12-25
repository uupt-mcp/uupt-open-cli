package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"uupt-open-cli/internal/config"
)

func TestOrderListRequest(t *testing.T) {
	var gotPath string
	var gotBody map[string]interface{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":1,"body":{"orderList":[]}}`))
	}))
	defer server.Close()

	cfg := &config.Config{AppId: "app", AppSecret: "key", OpenId: "user", ApiUrl: server.URL}

	if _, err := OrderList(cfg, 2, 1, "13000000000", 2025, 3); err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	if gotPath != "/openapiext/v3/mcp/orderList" {
		t.Fatalf("请求路径不正确: %s", gotPath)
	}
	var biz map[string]interface{}
	if err := json.Unmarshal([]byte(gotBody["biz"].(string)), &biz); err != nil {
		t.Fatalf("解析 biz 失败: %v", err)
	}
	if biz["pageIndex"] != float64(2) || biz["selectType"] != float64(1) || biz["selectNote"] != "13000000000" ||
		biz["queryYear"] != float64(2025) || biz["yearPageIndex"] != float64(3) {
		t.Fatalf("biz 参数不正确: %v", biz)
	}

	gotBody = nil
	if _, err := OrderList(cfg, 1, 0, "", 0, 0); err != nil {
		t.Fatalf("首次查询请求失败: %v", err)
	}
	biz = nil
	if err := json.Unmarshal([]byte(gotBody["biz"].(string)), &biz); err != nil {
		t.Fatalf("解析 biz 失败: %v", err)
	}
	if len(biz) != 1 || biz["pageIndex"] != float64(1) {
		t.Fatalf("首次查询应只传 pageIndex: %v", biz)
	}
}
