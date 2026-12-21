// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/app/learning/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryNoteDetailForAdminLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryNoteDetailForAdminLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryNoteDetailForAdminLogic {
	return &QueryNoteDetailForAdminLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryNoteDetailForAdminLogic) QueryNoteDetailForAdmin(id int64) (resp *types.NoteAdminDetailVO, err error) {
	n, err := l.svcCtx.NoteModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, notFoundErr()
		}
		return nil, err
	}
	return &types.NoteAdminDetailVO{Id: n.Id, Content: n.Content.String}, nil
}
