// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionIdsByBizIdsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionIdsByBizIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionIdsByBizIdsLogic {
	return &QueryQuestionIdsByBizIdsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryQuestionIdsByBizIds 根据业务 id 集合查询题目关联。
func (l *QueryQuestionIdsByBizIdsLogic) QueryQuestionIdsByBizIds(req *types.IdsReq) (resp []types.QuestionBizDTO, err error) {
	records, err := l.svcCtx.QuestionBizModel.FindByBizIds(l.ctx, req.Ids)
	if err != nil {
		return nil, err
	}
	resp = make([]types.QuestionBizDTO, 0, len(records))
	for _, r := range records {
		resp = append(resp, types.QuestionBizDTO{
			BizId:      nullInt64(r.BizId),
			QuestionId: nullInt64(r.QuestionId),
		})
	}
	return resp, nil
}

// nullInt64 将 sql.NullInt64 转为 int64（无效返回 0）。
func nullInt64(v sql.NullInt64) int64 {
	if v.Valid {
		return v.Int64
	}
	return 0
}
