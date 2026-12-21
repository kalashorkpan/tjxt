// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"
	"strconv"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"tianji/app/learning/api/internal/logic"
	"tianji/app/learning/api/internal/svc"
)

func hiddenReplyHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		hidden, _ := strconv.ParseBool(pathvar.Vars(r)["hidden"])
		l := logic.NewHiddenReplyLogic(r.Context(), svcCtx)
		err := l.HiddenReply(id, hidden)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
