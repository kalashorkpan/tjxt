// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"
	"tianji/app/exam/model"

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

// SaveQuestionBizInfoBatch 批量保存题目业务关联。
func (l *SaveQuestionBizInfoBatchLogic) SaveQuestionBizInfoBatch(req *types.QuestionBizListDTO) error {
	items := req.Items
	if len(items) == 0 {
		return nil
	}
	records := make([]*model.QuestionBiz, 0, len(items))
	for _, it := range items {
		if it.BizId <= 0 || it.QuestionId <= 0 {
			continue
		}
		records = append(records, &model.QuestionBiz{
			BizId:      sql.NullInt64{Int64: it.BizId, Valid: true},
			QuestionId: sql.NullInt64{Int64: it.QuestionId, Valid: true},
		})
	}
	return l.svcCtx.QuestionBizModel.InsertBatch(l.ctx, records)
}
