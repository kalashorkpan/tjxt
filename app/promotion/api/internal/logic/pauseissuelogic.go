// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type PauseIssueLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPauseIssueLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PauseIssueLogic {
	return &PauseIssueLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// PauseIssue 暂停发放优惠券。
func (l *PauseIssueLogic) PauseIssue(idStr string) error {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return errcode.ErrParamIllegal
	}
	coupon, err := l.svcCtx.CouponModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.New("优惠券不存在")
		}
		return err
	}
	coupon.Status = CouponStatusPause
	if err := l.svcCtx.CouponModel.Update(l.ctx, coupon); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
