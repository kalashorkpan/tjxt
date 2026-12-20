// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveQuestionBizInfoBatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveQuestionBizInfoBatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveQuestionBizInfoBatchLogic {
	return &SaveQuestionBizInfoBatchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveQuestionBizInfoBatchLogic) SaveQuestionBizInfoBatch(req *types.QuestionBizListDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
