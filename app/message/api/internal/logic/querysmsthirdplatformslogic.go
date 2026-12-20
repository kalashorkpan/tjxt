// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QuerySmsThirdPlatformsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuerySmsThirdPlatformsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuerySmsThirdPlatformsLogic {
	return &QuerySmsThirdPlatformsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuerySmsThirdPlatformsLogic) QuerySmsThirdPlatforms(req *types.PageQuery) (resp *types.SmsThirdPlatformPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
