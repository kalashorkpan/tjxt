// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateLearningPlansLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateLearningPlansLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateLearningPlansLogic {
	return &CreateLearningPlansLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateLearningPlansLogic) CreateLearningPlans(req *types.LearningPlanDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
