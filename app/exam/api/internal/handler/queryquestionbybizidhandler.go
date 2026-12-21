// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/exam/api/internal/logic"
	"tianji/app/exam/api/internal/svc"
)

func queryQuestionByBizIdHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bizId := r.URL.Query().Get("bizId")
		l := logic.NewQueryQuestionByBizIdLogic(r.Context(), svcCtx)
		resp, err := l.QueryQuestionByBizId(bizId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
