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

type QueryQuestionIdsByBizIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionIdsByBizIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionIdsByBizIdLogic {
	return &QueryQuestionIdsByBizIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryQuestionIdsByBizId 根据业务 id 查询题目关联。
func (l *QueryQuestionIdsByBizIdLogic) QueryQuestionIdsByBizId(idStr string) (resp []types.QuestionBizDTO, err error) {
	bizId, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}
	records, err := l.svcCtx.QuestionBizModel.FindByBizIds(l.ctx, []int64{bizId})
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
