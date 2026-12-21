// Package main 联调临时工具：模拟支付成功，调用 trade.HandlePaySuccess。
// 用法: go run scripts/mock_pay_success.go <orderId> <payOrderNo> <payChannel>
package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"tianji/app/trade/rpc/client/tradeservice"

	"github.com/zeromicro/go-zero/zrpc"
)

func main() {
	orderId, _ := strconv.ParseInt(os.Args[1], 10, 64)
	payOrderNo, _ := strconv.ParseInt(os.Args[2], 10, 64)
	payChannel := os.Args[3]

	client := tradeservice.NewTradeService(zrpc.MustNewClient(
		zrpc.NewEtcdClientConf([]string{"127.0.0.1:2379"}, "trade.rpc", "", ""),
	))
	resp, err := client.HandlePaySuccess(context.Background(), &tradeservice.HandlePaySuccessReq{
		BizOrderId:  orderId,
		PayOrderNo:  payOrderNo,
		PayChannel:  payChannel,
		SuccessTime: time.Now().Unix(),
	})
	if err != nil {
		fmt.Println("ERR:", err)
		os.Exit(1)
	}
	fmt.Printf("HandlePaySuccess: success=%v\n", resp.GetSuccess())
}
