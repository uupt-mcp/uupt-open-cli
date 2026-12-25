package command

import (
	"fmt"
	"os"

	"uupt-open-cli/internal/api"
	"uupt-open-cli/internal/config"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "查询订单列表",
	Run:   runOrderList,
}

var (
	listPageIndex     int
	listSelectType    int
	listSelectNote    string
	listQueryYear     int
	listYearPageIndex int
)

func init() {
	listCmd.Flags().IntVar(&listPageIndex, "page-index", 0, "累计页码（必填，首次查询传 1，翻页传上次返回的 nextPageIndex）")
	listCmd.Flags().IntVar(&listSelectType, "select-type", 0, "搜索类型：1=收件人电话，4=收货地址（不筛选时省略）")
	listCmd.Flags().StringVar(&listSelectNote, "select-note", "", "搜索内容：类型1传电话号码或连续数字片段，类型4传收货地址（不筛选时省略）")
	listCmd.Flags().IntVar(&listQueryYear, "query-year", 0, "查询年份（首次查询省略，翻页时传上次返回的 nextQueryYear，与 year-page-index 成对传递）")
	listCmd.Flags().IntVar(&listYearPageIndex, "year-page-index", 0, "年内页码（首次查询省略，翻页时传上次返回的 nextYearPageIndex，与 query-year 成对传递）")
	listCmd.MarkFlagRequired("page-index")
	RootCmd.AddCommand(listCmd)
}

func runOrderList(cmd *cobra.Command, args []string) {
	cfg := config.EnsureConfig(true)

	if listPageIndex < 1 {
		fmt.Fprintln(os.Stderr, "pageIndex 必须为正整数，首次查询传 1，翻页传上次返回的 nextPageIndex")
		os.Exit(1)
	}

	result, err := api.OrderList(cfg, listPageIndex, listSelectType, listSelectNote, listQueryYear, listYearPageIndex)
	if err != nil {
		fmt.Fprintf(os.Stderr, "查询订单列表失败: %s\n", err.Error())
		os.Exit(1)
	}
	formatOrderList(result, listPageIndex)
	printJSON(result)
}
