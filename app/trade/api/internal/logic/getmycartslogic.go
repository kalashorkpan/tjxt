// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"sort"

	"tianji/app/course/rpc/course"
	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMyCartsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMyCartsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMyCartsLogic {
	return &GetMyCartsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// GetMyCarts 获取购物车中的课程（对齐 Java CartServiceImpl.getMyCarts）。
func (l *GetMyCartsLogic) GetMyCarts() (resp []types.CartVO, err error) {
	userId := authctx.UserID(l.ctx)

	// 1. 查询我的购物车
	carts, err := l.svcCtx.CartModel.ListByUserId(l.ctx, userId)
	if err != nil {
		return nil, err
	}
	if len(carts) == 0 {
		return []types.CartVO{}, nil
	}

	// 2. 批量查询课程最新信息
	courseIds := make([]int64, 0, len(carts))
	for _, c := range carts {
		courseIds = append(courseIds, c.CourseId)
	}
	courseResp, err := l.svcCtx.CourseRpc.GetSimpleInfoList(l.ctx, &course.GetSimpleInfoListReq{Ids: courseIds})
	if err != nil {
		return nil, err
	}
	courseMap := make(map[int64]*course.CourseSimpleInfo, len(courseResp.GetList()))
	for _, info := range courseResp.GetList() {
		courseMap[info.GetId()] = info
	}

	// 3. 组装 VO
	now := nowUnix()
	list := make([]types.CartVO, 0, len(carts))
	for _, cart := range carts {
		vo := types.CartVO{
			Id:         cart.Id,
			CourseId:   cart.CourseId,
			CourseName: cart.CourseName,
			CoverUrl:   cart.CoverUrl,
			Price:      cart.Price,
		}
		info, ok := courseMap[cart.CourseId]
		if ok {
			vo.NowPrice = info.GetPrice()
			expired := info.GetPurchaseEndTime() != 0 && info.GetPurchaseEndTime() < now
			vo.Expired = expired
		}
		list = append(list, vo)
	}

	// 4. 排序：未过期在前，已过期在后；同状态按 id 倒序（新加入在前）
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Expired != list[j].Expired {
			return !list[i].Expired // 未过期(false) 排前面
		}
		return list[i].Id > list[j].Id
	})

	return list, nil
}
