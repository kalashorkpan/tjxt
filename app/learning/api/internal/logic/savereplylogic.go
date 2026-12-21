// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/app/learning/model"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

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

// SaveReply 新增回答。
func (l *SaveReplyLogic) SaveReply(req *types.ReplyDTO) error {
	r := &model.InteractionReply{
		Id:         snowflake.Next(),
		QuestionId: req.QuestionId,
		UserId:     authctx.UserID(l.ctx),
		Content:    req.Content,
		Anonymity:  boolToInt64(req.Anonymous),
	}
	if req.TargetReplyId != 0 {
		r.TargetReplyId = sql.NullInt64{Int64: req.TargetReplyId, Valid: true}
	}
	if _, err := l.svcCtx.InteractionReplyModel.Insert(l.ctx, r); err != nil {
		return errcode.ErrDbSave
	}
	return nil
}
