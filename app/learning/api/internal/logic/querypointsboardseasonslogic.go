// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryPointsBoardSeasonsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryPointsBoardSeasonsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryPointsBoardSeasonsLogic {
	return &QueryPointsBoardSeasonsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryPointsBoardSeasonsLogic) QueryPointsBoardSeasons() (resp []types.PointsBoardSeasonVO, err error) {
	list, err := l.svcCtx.PointsBoardSeasonModel.ListAll(l.ctx)
	if err != nil {
		return nil, err
	}
	vos := make([]types.PointsBoardSeasonVO, 0, len(list))
	for _, s := range list {
		vos = append(vos, types.PointsBoardSeasonVO{Season: int(s.Id), Name: s.Name})
	}
	return vos, nil
}
