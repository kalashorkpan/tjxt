package tradeservicelogic

import (
	"context"

	"tianji/app/trade/model"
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

// 查询课程购买信息（对齐 Java OrderDetailServiceImpl.getPurchaseInfoOfCourse）。
// 返回课程 id 与当前明细状态（未购买返回 status=0）。
func (l *GetPurchaseInfoOfCourseLogic) GetPurchaseInfoOfCourse(in *trade.GetPurchaseInfoOfCourseReq) (*trade.GetPurchaseInfoOfCourseResp, error) {
	detail, err := l.svcCtx.OrderDetailModel.FindByCourseId(l.ctx, in.GetCourseId())
	if err != nil {
		if err == model.ErrNotFound {
			return &trade.GetPurchaseInfoOfCourseResp{CourseId: in.GetCourseId(), Status: 0}, nil
		}
		return nil, err
	}
	return &trade.GetPurchaseInfoOfCourseResp{
		CourseId: detail.CourseId,
		Status:   int32(detail.Status),
	}, nil
}
