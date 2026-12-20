package userservicelogic

import (
	"context"

	"tianji/app/user/rpc/internal/svc"
	"tianji/app/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type ExchangeUserIdWithPhoneLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewExchangeUserIdWithPhoneLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExchangeUserIdWithPhoneLogic {
	return &ExchangeUserIdWithPhoneLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据手机号查询用户id
func (l *ExchangeUserIdWithPhoneLogic) ExchangeUserIdWithPhone(in *user.ExchangeUserIdWithPhoneReq) (*user.ExchangeUserIdWithPhoneResp, error) {
	// todo: add your logic here and delete this line

	return &user.ExchangeUserIdWithPhoneResp{}, nil
}
