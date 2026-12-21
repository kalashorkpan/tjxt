// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"fmt"

	"tianji/app/course/rpc/course"
	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/app/trade/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddCourse2CartLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddCourse2CartLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddCourse2CartLogic {
	return &AddCourse2CartLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// AddCourse2Cart 添加课程到购物车（对齐 Java CartServiceImpl.addCourse2Cart）。
func (l *AddCourse2CartLogic) AddCourse2Cart(req *types.CartsAddDTO) error {
	userId := authctx.UserID(l.ctx)
	courseId := req.CourseId

	// 1. 查询该课程是否已经在购物车
	exists, err := l.svcCtx.CartModel.FindByUserAndCourseId(l.ctx, userId, courseId)
	if err != nil {
		return err
	}
	if exists != nil {
		return nil // 已在购物车，幂等返回
	}

	// 2. 校验购物车是否超出上限
	maxAmount := l.svcCtx.Config.Trade.MaxCourseAmount
	if maxAmount <= 0 {
		maxAmount = 10
	}
	count, err := l.svcCtx.CartModel.CountByUserId(l.ctx, userId)
	if err != nil {
		return err
	}
	if count >= int64(maxAmount) {
		return errcode.New(fmt.Sprintf("用户购物车课程不能超过%d", maxAmount))
	}

	// 3. 查询课程信息（含价格、购买有效期）
	courses, err := l.svcCtx.CourseRpc.GetSimpleInfoList(l.ctx, &course.GetSimpleInfoListReq{Ids: []int64{courseId}})
	if err != nil {
		return err
	}
	list := courses.GetList()
	if len(list) == 0 {
		return errcode.New("课程不存在")
	}
	info := list[0]

	// 4. 判断是否过期
	if info.GetPurchaseEndTime() != 0 && info.GetPurchaseEndTime() < nowUnix() {
		return errcode.New("课程已过期")
	}

	// 5. 写入购物车
	cart := &model.Cart{
		Id:         snowflakeNext(),
		CourseId:   courseId,
		CourseName: info.GetName(),
		UserId:     userId,
		CoverUrl:   info.GetCoverUrl(),
		Price:      info.GetPrice(),
	}
	if _, err := l.svcCtx.CartModel.Insert(l.ctx, cart); err != nil {
		return err
	}

	return nil
}
