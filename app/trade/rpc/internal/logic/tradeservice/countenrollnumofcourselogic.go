package tradeservicelogic

import (
	"context"

	"tianji/app/trade/rpc/internal/svc"
	"tianji/app/trade/rpc/trade"

	"github.com/zeromicro/go-zero/core/logx"
)

type CountEnrollNumOfCourseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCountEnrollNumOfCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CountEnrollNumOfCourseLogic {
	return &CountEnrollNumOfCourseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 统计课程报名人数（对齐 Java OrderDetailServiceImpl.countEnrollNumOfCourse）。
func (l *CountEnrollNumOfCourseLogic) CountEnrollNumOfCourse(in *trade.CountEnrollNumOfCourseReq) (*trade.CountEnrollNumOfCourseResp, error) {
	nums, err := l.svcCtx.OrderDetailModel.CountEnrollByCourseIds(l.ctx, in.GetCourseIds())
	if err != nil {
		return nil, err
	}
	resp := make(map[int64]int32, len(nums))
	for id, n := range nums {
		resp[id] = int32(n)
	}
	return &trade.CountEnrollNumOfCourseResp{EnrollNums: resp}, nil
}
