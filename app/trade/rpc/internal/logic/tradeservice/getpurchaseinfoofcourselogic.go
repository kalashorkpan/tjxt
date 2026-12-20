package tradeservicelogic

import (
	"context"

	"tianji/app/trade/rpc/internal/svc"
	"tianji/app/trade/rpc/trade"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPurchaseInfoOfCourseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetPurchaseInfoOfCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPurchaseInfoOfCourseLogic {
	return &GetPurchaseInfoOfCourseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询课程购买信息
func (l *GetPurchaseInfoOfCourseLogic) GetPurchaseInfoOfCourse(in *trade.GetPurchaseInfoOfCourseReq) (*trade.GetPurchaseInfoOfCourseResp, error) {
	// todo: add your logic here and delete this line

	return &trade.GetPurchaseInfoOfCourseResp{}, nil
}
