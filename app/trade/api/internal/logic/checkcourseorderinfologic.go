// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/trade/api/internal/svc"
)

type CheckCourseOrderInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCheckCourseOrderInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckCourseOrderInfoLogic {
	return &CheckCourseOrderInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CheckCourseOrderInfoLogic) CheckCourseOrderInfo() (resp bool, err error) {
	// todo: add your logic here and delete this line

	return
}
