// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/search/api/internal/logic"
	"tianji/app/search/api/internal/svc"
)

func queryFreeTopNHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewQueryFreeTopNLogic(r.Context(), svcCtx)
		resp, err := l.QueryFreeTopN()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
