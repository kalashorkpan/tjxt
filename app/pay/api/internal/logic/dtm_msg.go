package logic

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"tianji/app/pay/api/internal/svc"
	"tianji/app/trade/rpc/client/tradeservice"
	"tianji/pkg/dtmx"

	"github.com/dtm-labs/dtm/client/dtmcli"
	"github.com/zeromicro/go-zero/core/logx"
)

// PayNotifyPayload 支付成功 MSG 携带的数据。
type PayNotifyPayload struct {
	PayOrderId  int64  `json:"payOrderId"`
	BizOrderId  int64  `json:"bizOrderId"`
	PayOrderNo  int64  `json:"payOrderNo"`
	PayChannel  string `json:"payChannel"`
	SuccessTime int64  `json:"successTime"`
}

// SubmitPaySuccessMsg 提交支付成功 MSG 事务。
// 本地事务（barrier 守卫）：更新支付单为成功；消息分支：可靠通知 trade 支付成功。
func SubmitPaySuccessMsg(ctx context.Context, svcCtx *svc.ServiceContext, p *PayNotifyPayload) error {
	gid := dtmx.NewGid()
	base := svcCtx.Config.Dtm.CallbackBaseUrl
	successTime := time.Unix(p.SuccessTime, 0)

	msg := dtmcli.NewMsg(svcCtx.Config.Dtm.Server, gid).
		Add(dtmx.BranchURL(base, "/dtm/pay/notify-trade"), p)

	// DoAndSubmit：Prepare → 本地事务(barrier) → Submit
	// queryPrepared 供 DTM 在悬挂/超时时反查本地事务是否提交
	err := msg.DoAndSubmit(dtmx.BranchURL(base, "/dtm/pay/query-prepared"), func(bb *dtmcli.BranchBarrier) error {
		return bb.CallWithDB(svcCtx.DB, func(tx *sql.Tx) error {
			updateSQL := fmt.Sprintf(
				"UPDATE `pay_order` SET `status` = 3, `notify_status` = 1, `pay_success_time` = ? WHERE `id` = ? AND `status` IN (0, 1)")
			_, err := tx.Exec(updateSQL, successTime, p.PayOrderId)
			return err
		})
	})
	if err != nil {
		logx.WithContext(ctx).Errorf("提交支付成功 MSG 失败 gid=%s payOrderId=%d err=%v", gid, p.PayOrderId, err)
	}
	return err
}

// PayNotifyTrade MSG 消息分支（barrier 守卫）：通知 trade 支付成功。
func PayNotifyTrade(ctx context.Context, svcCtx *svc.ServiceContext, bb *dtmcli.BranchBarrier, p *PayNotifyPayload) error {
	return bb.CallWithDB(svcCtx.DB, func(tx *sql.Tx) error {
		_, err := svcCtx.TradeRpc.HandlePaySuccess(ctx, &tradeservice.HandlePaySuccessReq{
			BizOrderId:  p.BizOrderId,
			PayOrderNo:  p.PayOrderNo,
			PayChannel:  p.PayChannel,
			SuccessTime: p.SuccessTime,
		})
		return err
	})
}

// PayQueryPrepared DTM 反查本地事务状态：向 barrier 表插入 rollback 标记，
// 依据是否已被 action 阶段占用判断本地事务是否提交。
func PayQueryPrepared(svcCtx *svc.ServiceContext, bb *dtmcli.BranchBarrier) error {
	return bb.QueryPrepared(svcCtx.DB)
}
