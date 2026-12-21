// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/media/api/internal/svc"
	"tianji/pkg/errcode"
)

type DeleteFileByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteFileByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteFileByIdLogic {
	return &DeleteFileByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteFileByIdLogic) DeleteFileById(id int64) error {
	if err := l.svcCtx.FileModel.Delete(l.ctx, id); err != nil {
		return errcode.ErrDbDelete
	}
	return nil
}
