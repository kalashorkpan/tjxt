// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/media/api/internal/svc"
	"tianji/app/media/api/internal/types"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteMediasLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteMediasLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteMediasLogic {
	return &DeleteMediasLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DeleteMedias 批量删除媒体（逻辑删除）。
func (l *DeleteMediasLogic) DeleteMedias(req *types.MediaIdsDTO) error {
	if len(req.MediaIds) == 0 {
		return errcode.ErrParamIllegal
	}
	if err := l.svcCtx.MediaModel.DeleteByIds(l.ctx, req.MediaIds); err != nil {
		return errcode.ErrDbDelete
	}
	return nil
}
