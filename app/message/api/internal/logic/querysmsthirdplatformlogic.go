// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"
	"tianji/app/message/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type QuerySmsThirdPlatformLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuerySmsThirdPlatformLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuerySmsThirdPlatformLogic {
	return &QuerySmsThirdPlatformLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuerySmsThirdPlatformLogic) QuerySmsThirdPlatform(id int64) (resp *types.SmsThirdPlatformDTO, err error) {
	p, err := l.svcCtx.SmsThirdPlatformModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, notFoundErr()
		}
		return nil, err
	}
	return &types.SmsThirdPlatformDTO{Id: p.Id, Name: p.Name}, nil
}
