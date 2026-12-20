// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/media/api/internal/svc"
	"tianji/app/media/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveMediaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveMediaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveMediaLogic {
	return &SaveMediaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveMediaLogic) SaveMedia(req *types.MediaUploadResultDTO) (resp *types.MediaDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
