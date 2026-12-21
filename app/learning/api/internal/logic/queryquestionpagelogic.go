// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionPageLogic {
	return &QueryQuestionPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryQuestionPageLogic) QueryQuestionPage(req *types.QuestionPageQuery) (resp *types.QuestionPageDTO, err error) {
	pageNo, pageSize := int64(req.PageNo), int64(req.PageSize)
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize
	userId := authctx.UserID(l.ctx)

	total, err := l.svcCtx.InteractionQuestionModel.CountByCondition(l.ctx, req.Keyword, userId, req.OnlyMine, req.CourseId)
	if err != nil {
		return nil, err
	}
	list, err := l.svcCtx.InteractionQuestionModel.FindByPage(l.ctx, req.Keyword, userId, req.OnlyMine, req.CourseId, offset, pageSize)
	if err != nil {
		return nil, err
	}

	vos := make([]types.QuestionVO, 0, len(list))
	for _, q := range list {
		vos = append(vos, types.QuestionVO{
			Id:        q.Id,
			Title:     q.Title,
			Content:   q.Description.String,
			AnswerNum: int(q.AnswerTimes),
			UserId:    q.UserId,
		})
	}
	return &types.QuestionPageDTO{Total: total, Pages: pages(total, pageSize), List: vos}, nil
}
