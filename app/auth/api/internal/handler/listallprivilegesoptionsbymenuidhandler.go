// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/auth/api/internal/logic"
	"tianji/app/auth/api/internal/svc"
)

func listAllPrivilegesOptionsByMenuIdHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		menuId := pathInt64(r, "menuId")
		l := logic.NewListAllPrivilegesOptionsByMenuIdLogic(r.Context(), svcCtx)
		resp, err := l.ListAllPrivilegesOptionsByMenuId(menuId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
