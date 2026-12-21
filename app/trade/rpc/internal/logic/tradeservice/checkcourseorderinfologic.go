package tradeservicelogic

import (
	"context"

	"tianji/app/trade/model"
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

// 校验课程订单信息（对齐 Java OrderDetailServiceImpl.checkCourseOrderInfo）。
// 已支付/已报名则 hasOrder=true。
func (l *CheckCourseOrderInfoLogic) CheckCourseOrderInfo(in *trade.CheckCourseOrderInfoReq) (*trade.CheckCourseOrderInfoResp, error) {
	detail, err := l.svcCtx.OrderDetailModel.FindByCourseId(l.ctx, in.GetCourseId())
	if err != nil {
		if err == model.ErrNotFound {
			return &trade.CheckCourseOrderInfoResp{HasOrder: false}, nil
		}
		return nil, err
	}
	return &trade.CheckCourseOrderInfoResp{HasOrder: detail != nil}, nil
}
