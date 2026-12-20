// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveReplyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveReplyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveReplyLogic {
	return &SaveReplyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveReplyLogic) SaveReply(req *types.ReplyDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
