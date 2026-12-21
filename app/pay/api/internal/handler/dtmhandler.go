package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"tianji/app/pay/api/internal/logic"
	"tianji/app/pay/api/internal/svc"

	"github.com/dtm-labs/dtm/client/dtmcli"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

// RegisterDtmHandlers 注册 DTM MSG 分支回调端点（DTM server 直调，无 JWT）。
func RegisterDtmHandlers(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodPost, Path: "/dtm/pay/notify-trade", Handler: dtmNotifyTradeHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/dtm/pay/query-prepared", Handler: dtmQueryPreparedHandler(svcCtx)},
	})
}

// dtmNotifyTradeHandler MSG 消息分支：通知 trade 支付成功（barrier 守卫幂等）。
func dtmNotifyTradeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bb, err := dtmcli.BarrierFromQuery(r.URL.Query())
		if err != nil {
			writeDtmResult(w, false)
			return
		}
		var p logic.PayNotifyPayload
		if r.Body != nil {
			data, _ := io.ReadAll(r.Body)
			if len(data) > 0 {
				if err := json.Unmarshal(data, &p); err != nil {
					writeDtmResult(w, false)
					return
				}
			}
		}
		if err := logic.PayNotifyTrade(r.Context(), svcCtx, bb, &p); err != nil {
			logx.WithContext(r.Context()).Errorf("dtm notify-trade failed gid=%s err=%v", bb.Gid, err)
			writeDtmResult(w, false)
			return
		}
		writeDtmResult(w, true)
	}
}

// dtmQueryPreparedHandler DTM 反查本地事务状态（MSG 悬挂保护）。
func dtmQueryPreparedHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bb, err := dtmcli.BarrierFromQuery(r.URL.Query())
		if err != nil {
			writeDtmResult(w, false)
			return
		}
		if err := logic.PayQueryPrepared(svcCtx, bb); err != nil {
			writeDtmResult(w, false)
			return
		}
		writeDtmResult(w, true)
	}
}

func writeDtmResult(w http.ResponseWriter, success bool) {
	w.Header().Set("Content-Type", "application/json")
	result := "FAILURE"
	if success {
		result = "SUCCESS"
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"dtm_result": result})
}
