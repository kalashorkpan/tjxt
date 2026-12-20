// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/media/api/internal/svc"
	"tianji/app/media/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPreviewSignatureLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPreviewSignatureLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPreviewSignatureLogic {
	return &GetPreviewSignatureLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPreviewSignatureLogic) GetPreviewSignature() (resp *types.VideoPlayVO, err error) {
	// todo: add your logic here and delete this line

	return
}
