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

type QueryQuestionByIdAdminLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionByIdAdminLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionByIdAdminLogic {
	return &QueryQuestionByIdAdminLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryQuestionByIdAdminLogic) QueryQuestionByIdAdmin(id int64) (resp *types.QuestionAdminVO, err error) {
	q, err := l.svcCtx.InteractionQuestionModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, notFoundErr()
		}
		return nil, err
	}
	return &types.QuestionAdminVO{Id: q.Id, Title: q.Title, Hidden: q.Hidden == 1}, nil
}
