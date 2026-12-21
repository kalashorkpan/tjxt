// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/auth/api/internal/logic"
	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"
)

func updatePrivilegeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PrivilegeDTO
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		req.Id = pathInt64(r, "id")
		l := logic.NewUpdatePrivilegeLogic(r.Context(), svcCtx)
		resp, err := l.UpdatePrivilege(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
