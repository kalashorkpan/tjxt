// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"
	"time"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"
	"tianji/app/promotion/model"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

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

// SaveCoupon 新增优惠券模板。
func (l *SaveCouponLogic) SaveCoupon(req *types.CouponFormDTO) error {
	// 解析时间（简化：忽略时间解析错误，置为空）
	var issueBegin, issueEnd, termBegin, termEnd sql.NullTime
	if t, err := time.Parse("2006-01-02 15:04:05", req.IssueBeginTime); err == nil {
		issueBegin = sql.NullTime{Time: t, Valid: true}
	}
	if t, err := time.Parse("2006-01-02 15:04:05", req.IssueEndTime); err == nil {
		issueEnd = sql.NullTime{Time: t, Valid: true}
	}
	if t, err := time.Parse("2006-01-02 15:04:05", req.UseBeginTime); err == nil {
		termBegin = sql.NullTime{Time: t, Valid: true}
	}
	if t, err := time.Parse("2006-01-02 15:04:05", req.UseEndTime); err == nil {
		termEnd = sql.NullTime{Time: t, Valid: true}
	}

	coupon := &model.Coupon{
		Id:                snowflake.Next(),
		Name:              req.Name,
		Type:              1, // 普通券
		DiscountType:      int64(req.Type),
		Specific:          false,
		DiscountValue:     int64(req.Discount),
		ThresholdAmount:   int64(req.Threshold),
		MaxDiscountAmount: 0,
		ObtainWay:         1, // 手动领取
		IssueBeginTime:    issueBegin,
		IssueEndTime:      issueEnd,
		TermDays:          0,
		TermBeginTime:     termBegin,
		TermEndTime:       termEnd,
		Status:            CouponStatusDraft,
		TotalNum:          int64(req.TotalNum),
		IssueNum:          0,
		UsedNum:           0,
		UserLimit:         1,
	}
	if _, err := l.svcCtx.CouponModel.Insert(l.ctx, coupon); err != nil {
		return errcode.ErrDbSave
	}
	return nil
}
