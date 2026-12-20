// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryNotePageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryNotePageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryNotePageLogic {
	return &QueryNotePageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryNotePageLogic) QueryNotePage(req *types.NotePageQuery) (resp *types.NotePageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
