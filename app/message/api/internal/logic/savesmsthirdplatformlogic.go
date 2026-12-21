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

type SaveSmsThirdPlatformLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveSmsThirdPlatformLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveSmsThirdPlatformLogic {
	return &SaveSmsThirdPlatformLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveSmsThirdPlatformLogic) SaveSmsThirdPlatform(req *types.SmsThirdPlatformFormDTO) (resp int64, err error) {
	// SmsThirdPlatform 的 id 为数据库自增，Insert 时不传入 id
	m := &model.SmsThirdPlatform{
		Name:    req.Name,
		Code:    req.Code,
		Status:  1, // 默认启用
		Creater: authctx.UserID(l.ctx),
		Updater: authctx.UserID(l.ctx),
	}
	res, err := l.svcCtx.SmsThirdPlatformModel.Insert(l.ctx, m)
	if err != nil {
		return 0, errcode.ErrDbSave
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, errcode.ErrDbSave
	}
	return id, nil
}
