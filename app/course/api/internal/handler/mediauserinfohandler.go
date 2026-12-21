// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"tianji/app/course/api/internal/logic"
	"tianji/app/course/api/internal/svc"
)

func mediaUserInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaIds := queryInt64List(r, "mediaIds")
		l := logic.NewMediaUserInfoLogic(r.Context(), svcCtx)
		resp, err := l.MediaUserInfo(mediaIds)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
