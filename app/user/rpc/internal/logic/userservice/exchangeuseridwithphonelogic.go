package userservicelogic

import (
	"context"

	"tianji/app/user/model"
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

// 根据手机号查询用户id（对齐 Java UserServiceImpl.exchangeUserIdWithPhone）。
func (l *ExchangeUserIdWithPhoneLogic) ExchangeUserIdWithPhone(in *user.ExchangeUserIdWithPhoneReq) (*user.ExchangeUserIdWithPhoneResp, error) {
	u, err := l.svcCtx.UserModel.FindOneByCellPhone(l.ctx, in.GetPhone())
	if err != nil {
		if err == model.ErrNotFound {
			return &user.ExchangeUserIdWithPhoneResp{}, nil
		}
		return nil, err
	}
	return &user.ExchangeUserIdWithPhoneResp{Id: u.Id}, nil
}
