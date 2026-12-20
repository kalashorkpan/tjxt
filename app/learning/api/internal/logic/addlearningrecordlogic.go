// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddLearningRecordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddLearningRecordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddLearningRecordLogic {
	return &AddLearningRecordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddLearningRecordLogic) AddLearningRecord(req *types.LearningRecordFormDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
