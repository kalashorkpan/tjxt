package promotionservicelogic

import (
	"context"

	"tianji/app/promotion/model"
	"tianji/app/promotion/rpc/internal/svc"
	"tianji/app/promotion/rpc/promotion"

	"github.com/zeromicro/go-zero/core/logx"
)

type FindDiscountSolutionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFindDiscountSolutionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindDiscountSolutionLogic {
	return &FindDiscountSolutionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// FindDiscountSolution 查询可用优惠方案（对齐 Java DiscountServiceImpl.findDiscountSolution）。
func (l *FindDiscountSolutionLogic) FindDiscountSolution(in *promotion.FindDiscountSolutionReq) (*promotion.FindDiscountSolutionResp, error) {
	// 转订单课程
	courses := make([]orderCourse, 0, len(in.GetCourses()))
	for _, c := range in.GetCourses() {
		courses = append(courses, orderCourse{
			CourseId: c.GetCourseId(),
			CateId:   c.GetCateId(),
			Price:    c.GetPrice(),
		})
	}

	// 1. 查询我的所有可用优惠券
	coupons, err := l.svcCtx.UserCouponModel.QueryMyCoupons(l.ctx, in.GetUserId())
	if err != nil {
		return nil, err
	}
	if len(coupons) == 0 {
		return &promotion.FindDiscountSolutionResp{}, nil
	}

	// 2. 初筛：计算订单总价，筛选可用券
	var totalAmount int64
	for _, c := range courses {
		totalAmount += c.Price
	}
	availableCoupons := make([]*model.UserCouponView, 0)
	for _, c := range coupons {
		d := getDiscount(c.DiscountType)
		if d != nil && d.CanUse(totalAmount, c) {
			availableCoupons = append(availableCoupons, c)
		}
	}
	if len(availableCoupons) == 0 {
		return &promotion.FindDiscountSolutionResp{}, nil
	}

	// 3. 细筛：找出每个优惠券可用的课程
	couponMap := findAvailableCoupon(l.ctx, l.svcCtx, availableCoupons, courses)
	if len(couponMap) == 0 {
		return &promotion.FindDiscountSolutionResp{}, nil
	}

	// 4. 排列组合出所有方案（含单券方案）
	filteredCoupons := make([]*model.UserCouponView, 0, len(couponMap))
	for _, c := range availableCoupons {
		if _, ok := couponMap[c.UserCouponId]; ok {
			filteredCoupons = append(filteredCoupons, c)
		}
	}
	solutions := permuteCoupons(filteredCoupons)
	// 添加单券方案
	for _, c := range filteredCoupons {
		solutions = append(solutions, []*model.UserCouponView{c})
	}

	// 5. 计算每个方案的优惠明细
	list := make([]*promotion.CouponDiscount, 0, len(solutions))
	for _, solution := range solutions {
		dto := calculateSolutionDiscount(couponMap, courses, solution)
		list = append(list, dto)
	}

	// 6. 筛选最优解
	best := findBestSolution(list)
	return &promotion.FindDiscountSolutionResp{List: best}, nil
}
