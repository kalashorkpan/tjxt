// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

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

// GetPreviewSignature 获取预览签名。
// 真实实现需调用腾讯云 VOD 预览签名 SDK；此处返回 Mock 结果占位。
func (l *GetPreviewSignatureLogic) GetPreviewSignature() (resp *types.VideoPlayVO, err error) {
	return &types.VideoPlayVO{
		Url:    "mock-preview-url",
		Expire: nowTime().Add(2 * time.Hour).Unix(),
	}, nil
}
