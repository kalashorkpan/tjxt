package examservicelogic

import (
	"context"

	"tianji/app/exam/rpc/exam"
	"tianji/app/exam/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionByIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryQuestionByIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionByIdsLogic {
	return &QueryQuestionByIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据id集合查询题目（对齐 Java QuestionServiceImpl.queryQuestionByIds）。
func (l *QueryQuestionByIdsLogic) QueryQuestionByIds(in *exam.QueryQuestionByIdsReq) (*exam.QueryQuestionByIdsResp, error) {
	questions, err := l.svcCtx.QuestionModel.FindByIds(l.ctx, in.GetIds())
	if err != nil {
		return nil, err
	}
	list := make([]*exam.QuestionDTO, 0, len(questions))
	for _, q := range questions {
		list = append(list, &exam.QuestionDTO{Id: q.Id, Score: int32(q.Score)})
	}
	return &exam.QueryQuestionByIdsResp{List: list}, nil
}
