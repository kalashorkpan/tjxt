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

type QueryOrdersDetailProgressLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryOrdersDetailProgressLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryOrdersDetailProgressLogic {
	return &QueryOrdersDetailProgressLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryOrdersDetailProgress 查询订单明细（管理员视角）。
func (l *QueryOrdersDetailProgressLogic) QueryOrdersDetailProgress(idStr string) (resp *types.OrderDetailAdminVO, err error) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}
	detail, err := l.svcCtx.OrderDetailModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcode.New("订单明细不存在")
		}
		return nil, err
	}
	return &types.OrderDetailAdminVO{
		Id:       detail.Id,
		OrderId:  detail.OrderId,
		CourseId: detail.CourseId,
	}, nil
}
