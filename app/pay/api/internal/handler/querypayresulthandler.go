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

func queryPayResultHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bizOrderId := pathvar.Vars(r)["bizOrderId"]
		l := logic.NewQueryPayResultLogic(r.Context(), svcCtx)
		resp, err := l.QueryPayResult(bizOrderId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
