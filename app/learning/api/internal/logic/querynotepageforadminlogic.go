// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryNotePageForAdminLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryNotePageForAdminLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryNotePageForAdminLogic {
	return &QueryNotePageForAdminLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryNotePageForAdminLogic) QueryNotePageForAdmin(req *types.NoteAdminPageQuery) (resp *types.NoteAdminPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
