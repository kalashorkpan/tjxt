// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
)

type RemoveGatherNoteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRemoveGatherNoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveGatherNoteLogic {
	return &RemoveGatherNoteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RemoveGatherNoteLogic) RemoveGatherNote() error {
	// todo: add your logic here and delete this line

	return nil
}
