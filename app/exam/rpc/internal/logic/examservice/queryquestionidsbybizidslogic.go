package examservicelogic

import (
	"context"

	"tianji/app/exam/rpc/exam"
	"tianji/app/exam/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionIdsByBizIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryQuestionIdsByBizIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionIdsByBizIdsLogic {
	return &QueryQuestionIdsByBizIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据业务id集合查询题目（对齐 Java QuestionBizServiceImpl.queryQuestionIdsByBizIds）。
func (l *QueryQuestionIdsByBizIdsLogic) QueryQuestionIdsByBizIds(in *exam.QueryQuestionIdsByBizIdsReq) (*exam.QueryQuestionIdsByBizIdsResp, error) {
	relations, err := l.svcCtx.QuestionBizModel.FindByBizIds(l.ctx, in.GetBizIds())
	if err != nil {
		return nil, err
	}
	list := make([]*exam.QuestionBiz, 0, len(relations))
	for _, r := range relations {
		item := &exam.QuestionBiz{}
		if r.BizId.Valid {
			item.BizId = r.BizId.Int64
		}
		if r.QuestionId.Valid {
			item.QuestionId = r.QuestionId.Int64
		}
		list = append(list, item)
	}
	return &exam.QueryQuestionIdsByBizIdsResp{List: list}, nil
}
