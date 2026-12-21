// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/auth/api/internal/logic"
	"tianji/app/auth/api/internal/svc"
)

func bindRolePrivilegesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roleId := pathInt64(r, "roleId")
		privilegeIds := parseIdList(r)
		l := logic.NewBindRolePrivilegesLogic(r.Context(), svcCtx)
		err := l.BindRolePrivileges(roleId, privilegeIds)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
