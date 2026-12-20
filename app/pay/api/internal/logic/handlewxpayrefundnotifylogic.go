// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/pay/api/internal/svc"
)

type HandleWxPayRefundNotifyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHandleWxPayRefundNotifyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandleWxPayRefundNotifyLogic {
	return &HandleWxPayRefundNotifyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HandleWxPayRefundNotifyLogic) HandleWxPayRefundNotify() (resp string, err error) {
	// todo: add your logic here and delete this line

	return
}
