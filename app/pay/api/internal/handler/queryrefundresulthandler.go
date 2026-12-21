// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"tianji/app/pay/api/internal/logic"
	"tianji/app/pay/api/internal/svc"
)

func queryRefundResultHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bizRefundOrderId := pathvar.Vars(r)["bizRefundOrderId"]
		l := logic.NewQueryRefundResultLogic(r.Context(), svcCtx)
		resp, err := l.QueryRefundResult(bizRefundOrderId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
