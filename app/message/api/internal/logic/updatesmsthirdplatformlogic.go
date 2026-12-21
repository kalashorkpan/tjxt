// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"
	"tianji/app/message/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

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
	if req.Id == 0 {
		return errcode.ErrParamIllegal
	}
	p, err := l.svcCtx.SmsThirdPlatformModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return notFoundErr()
		}
		return err
	}
	p.Name = req.Name
	p.Code = req.Code
	p.Updater = authctx.UserID(l.ctx)
	if err := l.svcCtx.SmsThirdPlatformModel.Update(l.ctx, p); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
