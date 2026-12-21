// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionByBizIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionByBizIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionByBizIdLogic {
	return &QueryQuestionByBizIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryQuestionByBizId 根据业务 id 查询题目列表。
func (l *QueryQuestionByBizIdLogic) QueryQuestionByBizId(bizIdStr string) (resp []types.QuestionDTO, err error) {
	bizId, err := strconv.ParseInt(bizIdStr, 10, 64)
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}
	records, err := l.svcCtx.QuestionBizModel.FindByBizIds(l.ctx, []int64{bizId})
	if err != nil {
		return nil, err
	}
	questionIds := make([]int64, 0, len(records))
	for _, r := range records {
		questionIds = append(questionIds, nullInt64(r.QuestionId))
	}
	questions, err := l.svcCtx.QuestionModel.FindByIds(l.ctx, questionIds)
	if err != nil {
		return nil, err
	}
	resp = make([]types.QuestionDTO, 0, len(questions))
	for _, q := range questions {
		resp = append(resp, types.QuestionDTO{
			Id:    q.Id,
			Score: int(q.Score),
		})
	}
	return resp, nil
}
