// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"tianji/app/promotion/api/internal/logic"
	"tianji/app/promotion/api/internal/svc"
)

func receiveCouponHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		couponId := pathvar.Vars(r)["couponId"]
		l := logic.NewReceiveCouponLogic(r.Context(), svcCtx)
		err := l.ReceiveCoupon(couponId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
