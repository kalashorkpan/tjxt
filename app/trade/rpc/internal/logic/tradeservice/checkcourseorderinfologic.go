package tradeservicelogic

import (
	"context"

	"tianji/app/trade/rpc/internal/svc"
	"tianji/app/trade/rpc/trade"

	"github.com/zeromicro/go-zero/core/logx"
)

type CheckCourseOrderInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCheckCourseOrderInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckCourseOrderInfoLogic {
	return &CheckCourseOrderInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 校验课程订单信息
func (l *CheckCourseOrderInfoLogic) CheckCourseOrderInfo(in *trade.CheckCourseOrderInfoReq) (*trade.CheckCourseOrderInfoResp, error) {
	// todo: add your logic here and delete this line

	return &trade.CheckCourseOrderInfoResp{}, nil
}
