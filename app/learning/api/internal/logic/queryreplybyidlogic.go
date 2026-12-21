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

type QueryReplyByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryReplyByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryReplyByIdLogic {
	return &QueryReplyByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryReplyByIdLogic) QueryReplyById(id int64) (resp *types.ReplyVO, err error) {
	r, err := l.svcCtx.InteractionReplyModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, notFoundErr()
		}
		return nil, err
	}
	return &types.ReplyVO{Id: r.Id, Content: r.Content, QuestionId: r.QuestionId, UserId: r.UserId}, nil
}
