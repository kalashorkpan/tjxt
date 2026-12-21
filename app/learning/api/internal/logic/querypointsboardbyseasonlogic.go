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
	list, err := l.svcCtx.PointsBoardModel.FindTopN(l.ctx, 10)
	if err != nil {
		return nil, err
	}
	board := make([]types.PointsBoardItemVO, 0, len(list))
	for i, b := range list {
		board = append(board, types.PointsBoardItemVO{Rank: i + 1, UserId: b.UserId, Points: int(b.Points)})
	}
	return &types.PointsBoardVO{Season: req.Season, Board: board}, nil
}
