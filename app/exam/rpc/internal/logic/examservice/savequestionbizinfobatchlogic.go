package examservicelogic

import (
	"context"
	"database/sql"

	"tianji/app/exam/model"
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

// 保存题目业务关联（对齐 Java QuestionBizServiceImpl.saveQuestionBizInfoBatch）。
func (l *SaveQuestionBizInfoBatchLogic) SaveQuestionBizInfoBatch(in *exam.SaveQuestionBizInfoBatchReq) (*exam.EmptyResp, error) {
	items := in.GetItems()
	if len(items) == 0 {
		return &exam.EmptyResp{}, nil
	}
	records := make([]*model.QuestionBiz, 0, len(items))
	for _, it := range items {
		if it.GetBizId() <= 0 || it.GetQuestionId() <= 0 {
			continue
		}
		records = append(records, &model.QuestionBiz{
			BizId:      sql.NullInt64{Int64: it.GetBizId(), Valid: true},
			QuestionId: sql.NullInt64{Int64: it.GetQuestionId(), Valid: true},
		})
	}
	if err := l.svcCtx.QuestionBizModel.InsertBatch(l.ctx, records); err != nil {
		return nil, err
	}
	return &exam.EmptyResp{}, nil
}
