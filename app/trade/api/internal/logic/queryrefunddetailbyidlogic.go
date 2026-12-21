// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"
	"tianji/app/trade/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryRefundDetailByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryRefundDetailByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryRefundDetailByIdLogic {
	return &QueryRefundDetailByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryRefundDetailById 根据退款 id 查询退款详情，对齐 Java RefundApplyServiceImpl.queryRefundDetailById。
func (l *QueryRefundDetailByIdLogic) QueryRefundDetailById(idStr string) (resp *types.RefundApplyVO, err error) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}

	apply, err := l.svcCtx.RefundApplyModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcode.New("退款申请不存在")
		}
		return nil, err
	}

	return &types.RefundApplyVO{
		Id:            apply.Id,
		OrderDetailId: apply.OrderDetailId,
		Status:        int(apply.Status),
		Reason:        apply.RefundReason,
	}, nil
}
