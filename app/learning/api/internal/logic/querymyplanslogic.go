// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMyPlansLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMyPlansLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMyPlansLogic {
	return &QueryMyPlansLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryMyPlansLogic) QueryMyPlans(req *types.PageQuery) (resp *types.LearningPlanPageVO, err error) {
	// todo: add your logic here and delete this line

	return
}
