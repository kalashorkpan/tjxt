// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/trade/api/internal/logic"
	"tianji/app/trade/api/internal/svc"
)

func getPurchaseInfoOfCourseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId := r.URL.Query().Get("courseId")
		l := logic.NewGetPurchaseInfoOfCourseLogic(r.Context(), svcCtx)
		resp, err := l.GetPurchaseInfoOfCourse(courseId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
