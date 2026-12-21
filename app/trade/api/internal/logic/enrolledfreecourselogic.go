// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"
	"strconv"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/app/trade/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type EnrolledFreeCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewEnrolledFreeCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EnrolledFreeCourseLogic {
	return &EnrolledFreeCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// EnrolledFreeCourse 免费课立刻报名：创建已报名状态的订单（金额 0）。
func (l *EnrolledFreeCourseLogic) EnrolledFreeCourse(courseIdStr string) (resp *types.PlaceOrderResultVO, err error) {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return nil, errcode.ErrUnauthorized
	}
	courseId, err := strconv.ParseInt(courseIdStr, 10, 64)
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}

	// 1.查询课程并校验上架
	courses, err := getOnShelfCourses(l.ctx, l.svcCtx, []int64{courseId})
	if err != nil {
		return nil, err
	}
	course := courses[0]
	// 2.校验是否免费
	if course.GetFree() != 1 {
		return nil, errcode.New("该课程不是免费课程")
	}

	// 3.创建订单
	orderId := snowflakeNext()
	order := &model.Order{
		Id:             orderId,
		UserId:         userId,
		Status:         OrderStatusEnrolled,
		Message:        orderStatusProgress[OrderStatusEnrolled],
		TotalAmount:    0,
		RealAmount:     0,
		DiscountAmount: 0,
		FinishTime:     sql.NullTime{Time: nowTime(), Valid: true},
		Creater:        userId,
		Updater:        userId,
	}

	// 4.订单明细
	detail := &model.OrderDetail{
		Id:             snowflakeNext(),
		OrderId:        orderId,
		UserId:         userId,
		CourseId:       courseId,
		Price:          course.GetPrice(),
		Name:           course.GetName(),
		CoverUrl:       course.GetCoverUrl(),
		ValidDuration:  toNullInt64(course.GetValidDuration()),
		DiscountAmount: 0,
		RealPayAmount:  0,
		Status:         OrderStatusEnrolled,
		Creater:        userId,
		Updater:        userId,
	}

	// 5.写入
	if _, err := l.svcCtx.OrderModel.Insert(l.ctx, order); err != nil {
		return nil, errcode.New("报名失败")
	}
	if err := l.svcCtx.OrderDetailModel.InsertBatch(l.ctx, []*model.OrderDetail{detail}); err != nil {
		return nil, errcode.New("报名失败")
	}

	// 6.通知报名成功（同步写入学习课表，阶段2后续通过 RPC 通知 learning）
	// 注：Java 端发 MQ 通知 learning 服务生成学习课表，Go 端此处留待 learning 链路联调

	return &types.PlaceOrderResultVO{
		OrderId:   orderId,
		PayAmount: 0,
		Status:    OrderStatusEnrolled,
	}, nil
}
