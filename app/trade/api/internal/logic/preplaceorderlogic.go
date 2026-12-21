// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type PrePlaceOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPrePlaceOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PrePlaceOrderLogic {
	return &PrePlaceOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// PrePlaceOrder 预下单：生成订单 id，返回课程与总价（不含优惠方案，优惠在阶段2后续接入 promotion）。
func (l *PrePlaceOrderLogic) PrePlaceOrder(courseIdsStr string) (resp *types.OrderConfirmVO, err error) {
	courseIds, err := parseIds(courseIdsStr)
	if err != nil {
		return nil, err
	}
	// 1.查询课程信息
	courses, err := getOnShelfCourses(l.ctx, l.svcCtx, courseIds)
	if err != nil {
		return nil, err
	}
	// 2.计算总价
	var total int64
	vos := make([]types.OrderCourseVO, 0, len(courses))
	for _, c := range courses {
		total += c.GetPrice()
		vos = append(vos, types.OrderCourseVO{
			Id:       c.GetId(),
			Name:     c.GetName(),
			CoverUrl: c.GetCoverUrl(),
			Price:    c.GetPrice(),
		})
	}
	// 3.生成订单 id（雪花 id，下单时复用）
	orderId := snowflake.Next()
	return &types.OrderConfirmVO{
		OrderId:     orderId,
		TotalAmount: total,
		Courses:     vos,
	}, nil
}
