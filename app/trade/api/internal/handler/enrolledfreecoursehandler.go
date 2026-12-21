// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"tianji/app/trade/api/internal/logic"
	"tianji/app/trade/api/internal/svc"
)

func enrolledFreeCourseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId := pathvar.Vars(r)["courseId"]
		l := logic.NewEnrolledFreeCourseLogic(r.Context(), svcCtx)
		resp, err := l.EnrolledFreeCourse(courseId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
