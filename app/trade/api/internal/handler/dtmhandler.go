package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"tianji/app/trade/api/internal/logic"
	"tianji/app/trade/api/internal/svc"

	"github.com/dtm-labs/dtm/client/dtmcli"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

// RegisterDtmHandlers 注册 DTM SAGA 分支回调端点。
// 这些端点由 DTM server 直接调用（不携带 JWT），走独立注册，不改动 goctl 生成的 routes.go。
func RegisterDtmHandlers(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodPost, Path: "/dtm/order/create", Handler: dtmOrderCreateHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/dtm/order/compensate", Handler: dtmOrderCompensateHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/dtm/coupon/writeoff", Handler: dtmCouponWriteOffHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/dtm/coupon/refund", Handler: dtmCouponRefundHandler(svcCtx)},
	})
}

// dtmCallback 解析 barrier query 与 payload，执行业务，按 DTM 约定回写结果。
func dtmCallback(svcCtx *svc.ServiceContext, w http.ResponseWriter, r *http.Request,
	busi func(bb *dtmcli.BranchBarrier, p []byte) error) {
	bb, err := dtmcli.BarrierFromQuery(r.URL.Query())
	if err != nil {
		writeDtmResult(w, false, err)
		return
	}
	var payload []byte
	if r.Body != nil {
		payload, _ = io.ReadAll(r.Body)
	}
	if err := busi(bb, payload); err != nil {
		logx.WithContext(r.Context()).Errorf("dtm branch failed gid=%s op=%s err=%v", bb.Gid, bb.Op, err)
		writeDtmResult(w, false, err)
		return
	}
	writeDtmResult(w, true, nil)
}

// writeDtmResult 按 DTM 约定返回结果：{"dtm_result":"SUCCESS"|"FAILURE"}。
func writeDtmResult(w http.ResponseWriter, success bool, err error) {
	w.Header().Set("Content-Type", "application/json")
	if !success {
		w.WriteHeader(http.StatusOK) // DTM 依据 body 的 dtm_result 判断，业务失败用 200 + FAILURE
		_ = json.NewEncoder(w).Encode(map[string]string{"dtm_result": "FAILURE"})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"dtm_result": "SUCCESS"})
}

func dtmOrderCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dtmCallback(svcCtx, w, r, func(bb *dtmcli.BranchBarrier, payload []byte) error {
			p, err := parseOrderSagaPayload(payload)
			if err != nil {
				return err
			}
			return logic.OrderCreate(svcCtx, bb, p)
		})
	}
}

func dtmOrderCompensateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dtmCallback(svcCtx, w, r, func(bb *dtmcli.BranchBarrier, payload []byte) error {
			p, err := parseOrderSagaPayload(payload)
			if err != nil {
				return err
			}
			return logic.OrderCompensate(svcCtx, bb, p)
		})
	}
}

func dtmCouponWriteOffHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dtmCallback(svcCtx, w, r, func(bb *dtmcli.BranchBarrier, payload []byte) error {
			p, err := parseOrderSagaPayload(payload)
			if err != nil {
				return err
			}
			return logic.CouponWriteOff(r.Context(), svcCtx, p)
		})
	}
}

func dtmCouponRefundHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dtmCallback(svcCtx, w, r, func(bb *dtmcli.BranchBarrier, payload []byte) error {
			p, err := parseOrderSagaPayload(payload)
			if err != nil {
				return err
			}
			return logic.CouponRefund(r.Context(), svcCtx, p)
		})
	}
}

// parseOrderSagaPayload 反序列化 SAGA payload。
func parseOrderSagaPayload(data []byte) (*logic.OrderSagaPayload, error) {
	var p logic.OrderSagaPayload
	if len(data) > 0 {
		if err := json.Unmarshal(data, &p); err != nil {
			return nil, err
		}
	}
	return &p, nil
}
