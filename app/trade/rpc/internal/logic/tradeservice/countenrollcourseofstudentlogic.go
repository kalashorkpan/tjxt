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

// 统计学员报名课程数
func (l *CountEnrollCourseOfStudentLogic) CountEnrollCourseOfStudent(in *trade.CountEnrollCourseOfStudentReq) (*trade.CountEnrollCourseOfStudentResp, error) {
	// todo: add your logic here and delete this line

	return &trade.CountEnrollCourseOfStudentResp{}, nil
}
