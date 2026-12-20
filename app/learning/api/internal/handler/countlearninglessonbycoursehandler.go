// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/learning/api/internal/logic"
	"tianji/app/learning/api/internal/svc"
)

func countLearningLessonByCourseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewCountLearningLessonByCourseLogic(r.Context(), svcCtx)
		resp, err := l.CountLearningLessonByCourse()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
