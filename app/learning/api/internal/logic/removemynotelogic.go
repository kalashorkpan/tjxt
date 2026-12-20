// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
)

type RemoveMyNoteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRemoveMyNoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveMyNoteLogic {
	return &RemoveMyNoteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RemoveMyNoteLogic) RemoveMyNote() error {
	// todo: add your logic here and delete this line

	return nil
}
