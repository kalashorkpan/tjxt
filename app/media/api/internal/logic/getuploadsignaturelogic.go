// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/media/api/internal/svc"
)

type GetUploadSignatureLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUploadSignatureLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUploadSignatureLogic {
	return &GetUploadSignatureLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// GetUploadSignature 获取上传签名。
// 真实实现需调用腾讯云 VOD/COS 签名 SDK；此处返回 Mock 签名占位。
func (l *GetUploadSignatureLogic) GetUploadSignature() (resp string, err error) {
	return "mock-upload-signature", nil
}
