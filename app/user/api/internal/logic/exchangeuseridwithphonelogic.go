// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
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

// ExchangeUserIdWithPhone 根据手机号查询用户 id。
func (l *ExchangeUserIdWithPhoneLogic) ExchangeUserIdWithPhone(phone string) (resp int64, err error) {
	u, err := l.svcCtx.UserModel.FindOneByCellPhone(l.ctx, phone)
	if err != nil {
		if err == model.ErrNotFound {
			return 0, errcode.ErrPhoneNotExists
		}
		return 0, err
	}
	return u.Id, nil
}
