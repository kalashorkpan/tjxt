// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryReplyPageAdminLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryReplyPageAdminLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryReplyPageAdminLogic {
	return &QueryReplyPageAdminLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryReplyPageAdminLogic) QueryReplyPageAdmin(req *types.ReplyPageQuery) (resp *types.ReplyPageDTO, err error) {
	pageNo, pageSize := int64(req.PageNo), int64(req.PageSize)
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize

	total, err := l.svcCtx.InteractionReplyModel.CountByQuestion(l.ctx, req.QuestionId)
	if err != nil {
		return nil, err
	}
	list, err := l.svcCtx.InteractionReplyModel.FindByQuestionPage(l.ctx, req.QuestionId, offset, pageSize)
	if err != nil {
		return nil, err
	}

	vos := make([]types.ReplyVO, 0, len(list))
	for _, r := range list {
		vos = append(vos, types.ReplyVO{Id: r.Id, Content: r.Content, QuestionId: r.QuestionId, UserId: r.UserId})
	}
	return &types.ReplyPageDTO{Total: total, Pages: pages(total, pageSize), List: vos}, nil
}
