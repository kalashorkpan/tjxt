// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/exam/api/internal/logic"
	"tianji/app/exam/api/internal/svc"
)

func countSubjectNumOfTeacherHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewCountSubjectNumOfTeacherLogic(r.Context(), svcCtx)
		resp, err := l.CountSubjectNumOfTeacher()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
