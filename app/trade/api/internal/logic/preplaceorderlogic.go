// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/rpc/client/promotionservice"
	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/pkg/authctx"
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

// PrePlaceOrder 预下单：生成订单 id，返回课程、总价与优惠方案（对齐 Java prePlaceOrder）。
func (l *PrePlaceOrderLogic) PrePlaceOrder(courseIdsStr string) (resp *types.OrderConfirmVO, err error) {
	userId := authctx.UserID(l.ctx)
	courseIds, err := parseIds(courseIdsStr)
	if err != nil {
		return nil, err
	}
	// 1.查询课程信息
	courses, err := getOnShelfCourses(l.ctx, l.svcCtx, courseIds)
	if err != nil {
		return nil, err
	}
	// 2.计算总价 + 组装课程 VO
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
	// 3.计算优惠方案（对齐 Java findDiscountSolution）
	orderCourses := make([]*promotionservice.OrderCourse, 0, len(courses))
	for _, c := range courses {
		orderCourses = append(orderCourses, &promotionservice.OrderCourse{
			CourseId: c.GetId(),
			CateId:   c.GetThirdCateId(),
			Price:    c.GetPrice(),
		})
	}
	discounts := make([]types.CouponDiscountVO, 0)
	solution, err := l.svcCtx.PromotionRpc.FindDiscountSolution(l.ctx, &promotionservice.FindDiscountSolutionReq{
		UserId:  userId,
		Courses: orderCourses,
	})
	if err != nil {
		// 优惠方案查询失败不阻断预下单（降级，优惠为空）
		l.Errorf("查询优惠方案失败 err=%v", err)
	} else {
		for _, d := range solution.GetList() {
			detail := make(map[int64]int64)
			for _, dd := range d.GetDiscountDetail() {
				detail[dd.GetCourseId()] = dd.GetDiscount()
			}
			discounts = append(discounts, types.CouponDiscountVO{
				Ids:            d.GetUserCouponIds(),
				Rules:          d.GetRules(),
				DiscountAmount: d.GetDiscountAmount(),
				DiscountDetail: detail,
			})
		}
	}
	// 4.生成订单 id（雪花 id，下单时复用）
	orderId := snowflake.Next()
	return &types.OrderConfirmVO{
		OrderId:     orderId,
		TotalAmount: total,
		Discounts:   discounts,
		Courses:     vos,
	}, nil
}
