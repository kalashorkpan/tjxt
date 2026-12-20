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
	// todo: add your logic here and delete this line

	return
}
