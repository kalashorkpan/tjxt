// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/app/learning/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionByIdLogic {
	return &QueryQuestionByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryQuestionByIdLogic) QueryQuestionById(id int64) (resp *types.QuestionVO, err error) {
	q, err := l.svcCtx.InteractionQuestionModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, notFoundErr()
		}
		return nil, err
	}
	return &types.QuestionVO{
		Id:        q.Id,
		Title:     q.Title,
		Content:   q.Description.String,
		AnswerNum: int(q.AnswerTimes),
		UserId:    q.UserId,
	}, nil
}
