// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/promotion/api/internal/svc"
	"tianji/app/promotion/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCodePageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryCodePageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCodePageLogic {
	return &QueryCodePageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryCodePageLogic) QueryCodePage(req *types.CodeQuery) (resp *types.ExchangeCodePageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
