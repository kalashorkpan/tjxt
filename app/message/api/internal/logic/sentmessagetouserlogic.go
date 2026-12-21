// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SentMessageToUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSentMessageToUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SentMessageToUserLogic {
	return &SentMessageToUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SentMessageToUserLogic) SentMessageToUser(req *types.UserInboxFormDTO) (resp int64, err error) {
	// todo: add your logic here and delete this line

	return
}
