// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/exam/api/internal/svc"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteQuestionByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteQuestionByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteQuestionByIdLogic {
	return &DeleteQuestionByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DeleteQuestionById 删除题目。
func (l *DeleteQuestionByIdLogic) DeleteQuestionById(idStr string) error {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return errcode.ErrParamIllegal
	}
	if err := l.svcCtx.QuestionModel.Delete(l.ctx, id); err != nil {
		return errcode.ErrDbDelete
	}
	// 同步删除详情
	if err := l.svcCtx.QuestionDetailModel.Delete(l.ctx, id); err != nil {
		return errcode.ErrDbDelete
	}
	return nil
}
