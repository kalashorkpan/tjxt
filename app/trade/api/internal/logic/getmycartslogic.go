// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/trade/api/internal/svc"
	"tianji/app/trade/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMyCartsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMyCartsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMyCartsLogic {
	return &GetMyCartsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMyCartsLogic) GetMyCarts() (resp []types.CartVO, err error) {
	// todo: add your logic here and delete this line

	return
}
