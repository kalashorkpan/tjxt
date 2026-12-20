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

// 统计课程报名人数
func (l *CountEnrollNumOfCourseLogic) CountEnrollNumOfCourse(in *trade.CountEnrollNumOfCourseReq) (*trade.CountEnrollNumOfCourseResp, error) {
	// todo: add your logic here and delete this line

	return &trade.CountEnrollNumOfCourseResp{}, nil
}
