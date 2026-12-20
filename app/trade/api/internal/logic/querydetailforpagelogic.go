// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryDetailForPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryDetailForPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryDetailForPageLogic {
	return &QueryDetailForPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryDetailForPageLogic) QueryDetailForPage(req *types.OrderDetailPageQuery) (resp *types.OrderDetailPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
