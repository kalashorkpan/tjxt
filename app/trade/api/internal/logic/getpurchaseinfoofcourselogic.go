// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/app/trade/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPurchaseInfoOfCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPurchaseInfoOfCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPurchaseInfoOfCourseLogic {
	return &GetPurchaseInfoOfCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// GetPurchaseInfoOfCourse 查询课程购买信息（已支付/已报名的订单明细）。
func (l *GetPurchaseInfoOfCourseLogic) GetPurchaseInfoOfCourse(courseIdStr string) (resp *types.OrderDetailVO, err error) {
	courseId, err := strconv.ParseInt(courseIdStr, 10, 64)
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}
	detail, err := l.svcCtx.OrderDetailModel.FindByCourseId(l.ctx, courseId)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcode.New("课程无购买记录")
		}
		return nil, err
	}
	return &types.OrderDetailVO{
		Id:            detail.Id,
		OrderId:       detail.OrderId,
		CourseId:      detail.CourseId,
		Name:          detail.Name,
		CoverUrl:      detail.CoverUrl,
		Price:         detail.Price,
		RealPayAmount: detail.RealPayAmount,
		RefundStatus:  nullInt64ToInt64(detail.RefundStatus),
	}, nil
}
