// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/auth/api/internal/logic"
	"tianji/app/auth/api/internal/svc"
)

func listPrivilegeByRoleIdHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roleId := pathInt64(r, "roleId")
		menuId := pathInt64(r, "menuId")
		l := logic.NewListPrivilegeByRoleIdLogic(r.Context(), svcCtx)
		resp, err := l.ListPrivilegeByRoleId(roleId, menuId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
