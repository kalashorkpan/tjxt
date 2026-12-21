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

// QueryQuestionPageAdmin 管理端分页查询问题（包含隐藏）。
func (l *QueryQuestionPageAdminLogic) QueryQuestionPageAdmin(req *types.QuestionPageQuery) (resp *types.QuestionAdminPageDTO, err error) {
	pageNo, pageSize := int64(req.PageNo), int64(req.PageSize)
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize

	total, err := l.svcCtx.InteractionQuestionModel.CountByCondition(l.ctx, req.Keyword, 0, false, req.CourseId)
	if err != nil {
		return nil, err
	}
	list, err := l.svcCtx.InteractionQuestionModel.FindByPage(l.ctx, req.Keyword, 0, false, req.CourseId, offset, pageSize)
	if err != nil {
		return nil, err
	}

	vos := make([]types.QuestionAdminVO, 0, len(list))
	for _, q := range list {
		vos = append(vos, types.QuestionAdminVO{Id: q.Id, Title: q.Title, Hidden: q.Hidden == 1})
	}
	return &types.QuestionAdminPageDTO{Total: total, Pages: pages(total, pageSize), List: vos}, nil
}
