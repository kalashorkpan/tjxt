// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"
	"strconv"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"tianji/app/message/api/internal/logic"
	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"
)

func updateSmsThirdPlatformHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SmsThirdPlatformFormDTO
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		id, err := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		req.Id = id

		l := logic.NewUpdateSmsThirdPlatformLogic(r.Context(), svcCtx)
		err = l.UpdateSmsThirdPlatform(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
