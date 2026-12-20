// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/trade/api/internal/svc"
)

type DeleteCartByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteCartByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCartByIdLogic {
	return &DeleteCartByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteCartByIdLogic) DeleteCartById() error {
	// todo: add your logic here and delete this line

	return nil
}
