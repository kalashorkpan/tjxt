// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateSmsThirdPlatformLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateSmsThirdPlatformLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateSmsThirdPlatformLogic {
	return &UpdateSmsThirdPlatformLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateSmsThirdPlatformLogic) UpdateSmsThirdPlatform(req *types.SmsThirdPlatformFormDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
