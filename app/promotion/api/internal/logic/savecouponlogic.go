// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveCouponLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveCouponLogic {
	return &SaveCouponLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveCouponLogic) SaveCoupon(req *types.CouponFormDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
