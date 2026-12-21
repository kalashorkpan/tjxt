// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/auth/api/internal/logic"
	"tianji/app/auth/api/internal/svc"
)

func deleteRolePrivilegesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roleId := pathInt64(r, "roleId")
		l := logic.NewDeleteRolePrivilegesLogic(r.Context(), svcCtx)
		err := l.DeleteRolePrivileges(roleId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
