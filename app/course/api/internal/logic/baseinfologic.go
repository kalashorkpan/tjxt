// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BaseInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBaseInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BaseInfoLogic {
	return &BaseInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BaseInfoLogic) BaseInfo() (resp *types.CourseBaseInfoVO, err error) {
	// todo: add your logic here and delete this line

	return
}
