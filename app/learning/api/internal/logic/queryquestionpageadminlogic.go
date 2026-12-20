// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryQuestionPageAdminLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryQuestionPageAdminLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryQuestionPageAdminLogic {
	return &QueryQuestionPageAdminLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryQuestionPageAdminLogic) QueryQuestionPageAdmin(req *types.QuestionPageQuery) (resp *types.QuestionAdminPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
