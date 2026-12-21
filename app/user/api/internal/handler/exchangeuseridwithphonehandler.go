// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/user/api/internal/logic"
	"tianji/app/user/api/internal/svc"
)

func exchangeUserIdWithPhoneHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		phone := r.URL.Query().Get("phone")
		l := logic.NewExchangeUserIdWithPhoneLogic(r.Context(), svcCtx)
		resp, err := l.ExchangeUserIdWithPhone(phone)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
