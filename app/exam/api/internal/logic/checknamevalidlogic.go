// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type CheckNameValidLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCheckNameValidLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckNameValidLogic {
	return &CheckNameValidLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// CheckNameValid 校验题干名称是否可用（不存在则为可用 true）。
func (l *CheckNameValidLogic) CheckNameValid(name string) (resp bool, err error) {
	_, err = l.svcCtx.QuestionModel.FindByName(l.ctx, name)
	if err == model.ErrNotFound {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, nil
}
