// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/course/api/internal/logic"
	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
)

func catasSaveHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CataSaveListDTO
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		courseId := pathInt64(r, "id")
		step := pathInt(r, "step")
		l := logic.NewCatasSaveLogic(r.Context(), svcCtx)
		err := l.CatasSave(courseId, step, &req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
