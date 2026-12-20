package examservicelogic

import (
	"context"

	"tianji/app/exam/rpc/exam"
	"tianji/app/exam/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveQuestionBizInfoBatchLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSaveQuestionBizInfoBatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveQuestionBizInfoBatchLogic {
	return &SaveQuestionBizInfoBatchLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 保存题目业务关联
func (l *SaveQuestionBizInfoBatchLogic) SaveQuestionBizInfoBatch(in *exam.SaveQuestionBizInfoBatchReq) (*exam.EmptyResp, error) {
	// todo: add your logic here and delete this line

	return &exam.EmptyResp{}, nil
}
