// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyCouponPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyCouponPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyCouponPageLogic {
	return &QueryMyCouponPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryMyCouponPage 分页查询我的优惠券。
func (l *QueryMyCouponPageLogic) QueryMyCouponPage(req *types.UserCouponQuery) (resp *types.CouponPageDTO, err error) {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return nil, errcode.ErrUnauthorized
	}
	if req.PageNo < 1 {
		req.PageNo = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	offset := int64((req.PageNo - 1) * req.PageSize)
	limit := int64(req.PageSize)

	userCoupons, err := l.svcCtx.UserCouponModel.FindByUserPage(l.ctx, userId, int64(req.Status), offset, limit)
	if err != nil {
		return nil, err
	}
	total, err := l.svcCtx.UserCouponModel.CountByUser(l.ctx, userId, int64(req.Status))
	if err != nil {
		return nil, err
	}

	// 查询优惠券模板信息
	couponIds := make([]int64, 0, len(userCoupons))
	for _, uc := range userCoupons {
		couponIds = append(couponIds, uc.CouponId)
	}
	coupons, _ := l.svcCtx.CouponModel.FindByIds(l.ctx, couponIds)
	couponMap := make(map[int64]*types.CouponPageVO, len(coupons))
	if coupons != nil {
		for _, c := range coupons {
			couponMap[c.Id] = &types.CouponPageVO{Id: c.Id, Name: c.Name, Status: int(c.Status)}
		}
	}

	list := make([]types.CouponPageVO, 0, len(userCoupons))
	for _, uc := range userCoupons {
		if v, ok := couponMap[uc.CouponId]; ok {
			list = append(list, *v)
		}
	}
	pages := (total + limit - 1) / limit
	return &types.CouponPageDTO{Total: total, Pages: pages, List: list}, nil
}
