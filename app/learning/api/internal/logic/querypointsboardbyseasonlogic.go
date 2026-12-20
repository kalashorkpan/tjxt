// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryPointsBoardBySeasonLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryPointsBoardBySeasonLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryPointsBoardBySeasonLogic {
	return &QueryPointsBoardBySeasonLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryPointsBoardBySeasonLogic) QueryPointsBoardBySeason(req *types.PointsBoardQuery) (resp *types.PointsBoardVO, err error) {
	// todo: add your logic here and delete this line

	return
}
