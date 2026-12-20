// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyPointsTodayLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyPointsTodayLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyPointsTodayLogic {
	return &QueryMyPointsTodayLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryMyPointsTodayLogic) QueryMyPointsToday() (resp []types.PointsStatisticsVO, err error) {
	// todo: add your logic here and delete this line

	return
}
