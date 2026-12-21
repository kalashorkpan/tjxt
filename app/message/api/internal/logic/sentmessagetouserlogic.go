// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/message/api/internal/svc"
	"tianji/app/message/api/internal/types"
	"tianji/app/message/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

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

// SentMessageToUser 向用户发送站内信（写入收件箱）。
func (l *SentMessageToUserLogic) SentMessageToUser(req *types.UserInboxFormDTO) (resp int64, err error) {
	now := nowTime()
	m := &model.UserInbox{
		Id:         snowflake.Next(),
		UserId:     req.UserId,
		Type:       NoticeTypeDM,
		Content:    req.Content,
		IsRead:     0,
		Publisher:  authctx.UserID(l.ctx),
		PushTime:   now,
		ExpireTime: now.AddDate(1, 0, 0),
	}
	if _, err := l.svcCtx.UserInboxModel.Insert(l.ctx, m); err != nil {
		return 0, errcode.ErrDbSave
	}
	return m.Id, nil
}
