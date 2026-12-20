// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/data/api/internal/svc"
	"tianji/app/data/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetTodayDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetTodayDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetTodayDataLogic {
	return &SetTodayDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetTodayDataLogic) SetTodayData(req *types.TodayDataDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
