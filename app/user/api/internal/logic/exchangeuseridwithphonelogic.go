// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/user/api/internal/svc"
)

type ExchangeUserIdWithPhoneLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewExchangeUserIdWithPhoneLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExchangeUserIdWithPhoneLogic {
	return &ExchangeUserIdWithPhoneLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ExchangeUserIdWithPhoneLogic) ExchangeUserIdWithPhone() (resp int64, err error) {
	// todo: add your logic here and delete this line

	return
}
