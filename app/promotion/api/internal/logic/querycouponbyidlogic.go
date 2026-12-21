// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"
	"tianji/app/promotion/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCouponByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryCouponByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCouponByIdLogic {
	return &QueryCouponByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryCouponById 查询优惠券详情。
func (l *QueryCouponByIdLogic) QueryCouponById(idStr string) (resp *types.CouponDetailVO, err error) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}
	c, err := l.svcCtx.CouponModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcode.New("优惠券不存在")
		}
		return nil, err
	}
	return &types.CouponDetailVO{
		Id:       c.Id,
		Name:     c.Name,
		Type:     int(c.DiscountType),
		Discount: int(c.DiscountValue),
	}, nil
}
