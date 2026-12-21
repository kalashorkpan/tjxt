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

func removeGatherNoteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		noteId, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		l := logic.NewRemoveGatherNoteLogic(r.Context(), svcCtx)
		err := l.RemoveGatherNote(noteId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
