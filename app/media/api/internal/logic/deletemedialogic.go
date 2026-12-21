// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/media/api/internal/svc"
	"tianji/pkg/errcode"
)

type DeleteMediaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteMediaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteMediaLogic {
	return &DeleteMediaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteMediaLogic) DeleteMedia(mediaId int64) error {
	if err := l.svcCtx.MediaModel.Delete(l.ctx, mediaId); err != nil {
		return errcode.ErrDbDelete
	}
	return nil
}
