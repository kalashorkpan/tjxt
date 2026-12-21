package promotionservicelogic

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"tianji/app/promotion/model"
	"tianji/app/promotion/rpc/internal/svc"
	"tianji/app/promotion/rpc/promotion"
)

// orderCourse 订单课程（内部计算用）。
type orderCourse struct {
	CourseId int64
	CateId   int64
	Price    int64
}

// findAvailableCoupon 细筛：找出每个优惠券可用的课程（对齐 Java findAvailableCoupon）。
func findAvailableCoupon(ctx context.Context, svcCtx *svc.ServiceContext, coupons []*model.UserCouponView, courses []orderCourse) map[int64][]orderCourse {
	m := make(map[int64][]orderCourse, len(coupons))
	for _, coupon := range coupons {
		// 1. 找出优惠券可用的课程
		availableCourses := courses
		if coupon.Specific {
			// 限定了范围，查询券的可用范围（分类 id）
			scopes, err := svcCtx.CouponScopeModel.FindByCouponId(ctx, coupon.CouponId)
			if err != nil {
				continue
			}
			scopeIds := make(map[int64]struct{}, len(scopes))
			for _, s := range scopes {
				scopeIds[s.BizId] = struct{}{}
			}
			// 筛选课程（按分类）
			filtered := make([]orderCourse, 0)
			for _, c := range courses {
				if _, ok := scopeIds[c.CateId]; ok {
					filtered = append(filtered, c)
				}
			}
			availableCourses = filtered
		}
		if len(availableCourses) == 0 {
			continue
		}
		// 2. 计算课程总价
		var total int64
		for _, c := range availableCourses {
			total += c.Price
		}
		// 3. 判断是否可用
		d := getDiscount(coupon.DiscountType)
		if d != nil && d.CanUse(total, coupon) {
			m[coupon.UserCouponId] = availableCourses
		}
	}
	return m
}

// calculateSolutionDiscount 计算方案优惠明细（对齐 Java calculateSolutionDiscount）。
func calculateSolutionDiscount(couponMap map[int64][]orderCourse, courses []orderCourse, solution []*model.UserCouponView) *promotion.CouponDiscount {
	dto := &promotion.CouponDiscount{}
	// 初始化折扣明细映射：课程id -> 优惠金额
	detailMap := make(map[int64]int64, len(courses))
	for _, c := range courses {
		detailMap[c.CourseId] = 0
	}

	for _, coupon := range solution {
		// 1. 获取优惠券限定范围对应的课程
		availableCourses := couponMap[coupon.UserCouponId]
		// 2. 计算课程总价（课程原价 - 已分摊优惠）
		var total int64
		for _, c := range availableCourses {
			total += c.Price - detailMap[c.CourseId]
		}
		// 3. 判断是否可用
		d := getDiscount(coupon.DiscountType)
		if d == nil || !d.CanUse(total, coupon) {
			continue
		}
		// 4. 计算优惠金额
		discountAmount := d.CalculateDiscount(total, coupon)
		// 5. 计算优惠明细（按课程价格比例分摊）
		calculateDiscountDetails(detailMap, availableCourses, total, discountAmount)
		// 6. 更新 DTO
		dto.UserCouponIds = append(dto.UserCouponIds, coupon.UserCouponId)
		dto.Rules = append(dto.Rules, d.GetRule(coupon))
		dto.DiscountAmount += discountAmount
	}

	// 转 discountDetail 为 repeated 结构
	for courseId, discount := range detailMap {
		dto.DiscountDetail = append(dto.DiscountDetail, &promotion.DiscountDetail{
			CourseId: courseId,
			Discount: discount,
		})
	}
	return dto
}

// calculateDiscountDetails 计算优惠明细（按课程价格比例分摊，对齐 Java calculateDiscountDetails）。
func calculateDiscountDetails(detailMap map[int64]int64, courses []orderCourse, totalAmount, discountAmount int64) {
	times := 0
	remainDiscount := discountAmount
	for _, course := range courses {
		times++
		var discount int64
		if times == len(courses) {
			// 最后一个课程：总折扣 - 之前所有课程折扣之和
			discount = remainDiscount
		} else {
			// 按课程价格占比分摊
			discount = discountAmount * course.Price / totalAmount
			remainDiscount -= discount
		}
		detailMap[course.CourseId] += discount
	}
}

// permuteCoupons 生成优惠券的所有排列组合方案（对齐 Java PermuteUtil.permute，返回组合索引排列）。
// 注意：Java 实际是全排列（permute），但方案计算时组合内顺序会影响优惠分摊结果。
// 为对齐 Java 行为，这里复刻全排列。
func permuteCoupons(coupons []*model.UserCouponView) [][]*model.UserCouponView {
	var res [][]*model.UserCouponView
	backtrack(coupons, &res, 0)
	return res
}

func backtrack(input []*model.UserCouponView, res *[][]*model.UserCouponView, first int) {
	n := len(input)
	if first == n {
		// 拷贝一份（不能直接引用可变 input）
		cp := make([]*model.UserCouponView, n)
		copy(cp, input)
		*res = append(*res, cp)
		return
	}
	for i := first; i < n; i++ {
		input[first], input[i] = input[i], input[first]
		backtrack(input, res, first+1)
		input[first], input[i] = input[i], input[first]
	}
}

// findBestSolution 筛选最优解（对齐 Java findBestSolution）。
func findBestSolution(list []*promotion.CouponDiscount) []*promotion.CouponDiscount {
	moreDiscountMap := make(map[string]*promotion.CouponDiscount)
	lessCouponMap := make(map[int64]*promotion.CouponDiscount)

	for _, solution := range list {
		// 1. 计算当前方案的 id 组合（排序后拼接）
		ids := append([]int64{}, solution.UserCouponIds...)
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		keyParts := make([]string, len(ids))
		for i, id := range ids {
			keyParts[i] = strconv.FormatInt(id, 10)
		}
		idKey := strings.Join(keyParts, ",")

		// 2. 用券相同时，优惠金额是否更大
		if best, ok := moreDiscountMap[idKey]; ok && best.DiscountAmount >= solution.DiscountAmount {
			continue
		}
		// 3. 金额相同时，用券数量是否更少
		if best, ok := lessCouponMap[solution.DiscountAmount]; ok && len(solution.UserCouponIds) > 1 && len(best.UserCouponIds) <= len(solution.UserCouponIds) {
			continue
		}
		// 4. 更新最优解
		moreDiscountMap[idKey] = solution
		lessCouponMap[solution.DiscountAmount] = solution
	}

	// 5. 求交集（两个 map 里都存在的方案）
	bestSet := make(map[*promotion.CouponDiscount]struct{})
	bestSolutions := make([]*promotion.CouponDiscount, 0)
	for _, v := range moreDiscountMap {
		if _, ok := lessCouponMap[v.DiscountAmount]; ok && lessCouponMap[v.DiscountAmount] == v {
			bestSet[v] = struct{}{}
		}
	}
	for s := range bestSet {
		bestSolutions = append(bestSolutions, s)
	}

	// 6. 按优惠金额降序排序
	sort.Slice(bestSolutions, func(i, j int) bool {
		return bestSolutions[i].DiscountAmount > bestSolutions[j].DiscountAmount
	})
	return bestSolutions
}
