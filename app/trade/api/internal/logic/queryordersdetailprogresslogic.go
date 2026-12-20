// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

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

func (l *QueryOrdersDetailProgressLogic) QueryOrdersDetailProgress() (resp *types.OrderDetailAdminVO, err error) {
	// todo: add your logic here and delete this line

	return
}
