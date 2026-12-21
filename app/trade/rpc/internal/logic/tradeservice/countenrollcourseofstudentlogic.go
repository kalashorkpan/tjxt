package tradeservicelogic

import (
	"context"

	"tianji/app/trade/rpc/internal/svc"
	"tianji/app/trade/rpc/trade"

	"github.com/zeromicro/go-zero/core/logx"
)

type CountEnrollCourseOfStudentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCountEnrollCourseOfStudentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CountEnrollCourseOfStudentLogic {
	return &CountEnrollCourseOfStudentLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 统计学员报名课程数（对齐 Java OrderDetailServiceImpl.countEnrollCourseOfStudent）。
func (l *CountEnrollCourseOfStudentLogic) CountEnrollCourseOfStudent(in *trade.CountEnrollCourseOfStudentReq) (*trade.CountEnrollCourseOfStudentResp, error) {
	nums, err := l.svcCtx.OrderDetailModel.CountEnrollByUserIds(l.ctx, in.GetStudentIds())
	if err != nil {
		return nil, err
	}
	resp := make(map[int64]int32, len(nums))
	for id, n := range nums {
		resp[id] = int32(n)
	}
	return &trade.CountEnrollCourseOfStudentResp{EnrollCourses: resp}, nil
}
