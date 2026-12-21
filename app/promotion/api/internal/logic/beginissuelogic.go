// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"
	"tianji/app/promotion/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type BeginIssueLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBeginIssueLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BeginIssueLogic {
	return &BeginIssueLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// BeginIssue 开始发放优惠券。
func (l *BeginIssueLogic) BeginIssue(req *types.CouponIssueFormDTO) error {
	coupon, err := l.svcCtx.CouponModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.New("优惠券不存在")
		}
		return err
	}
	coupon.Status = CouponStatusIssued
	if err := l.svcCtx.CouponModel.Update(l.ctx, coupon); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
