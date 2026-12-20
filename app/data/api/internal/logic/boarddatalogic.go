// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/data/api/internal/svc"
	"tianji/app/data/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BoardDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBoardDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BoardDataLogic {
	return &BoardDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BoardDataLogic) BoardData(req *types.BoardDataReq) (resp *types.EchartsVO, err error) {
	// todo: add your logic here and delete this line

	return
}
