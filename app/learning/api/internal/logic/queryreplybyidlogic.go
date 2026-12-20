// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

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

func (l *QueryReplyByIdLogic) QueryReplyById() (resp *types.ReplyVO, err error) {
	// todo: add your logic here and delete this line

	return
}
