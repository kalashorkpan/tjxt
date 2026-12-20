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

func (l *GetUploadSignatureLogic) GetUploadSignature() (resp string, err error) {
	// todo: add your logic here and delete this line

	return
}
