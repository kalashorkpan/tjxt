// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"fmt"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/search/api/internal/logic"
	"tianji/app/search/api/internal/svc"
)

func handleCoursesDownHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		var courseIds []int64
		for _, v := range r.Form["courseIds"] {
			var id int64
			if _, err := fmt.Sscan(v, &id); err == nil {
				courseIds = append(courseIds, id)
			}
		}
		l := logic.NewHandleCoursesDownLogic(r.Context(), svcCtx)
		err := l.HandleCoursesDown(courseIds)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
