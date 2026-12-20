// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/learning/api/internal/svc"
)

type IsLessonValidLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewIsLessonValidLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IsLessonValidLogic {
	return &IsLessonValidLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *IsLessonValidLogic) IsLessonValid() (resp int64, err error) {
	// todo: add your logic here and delete this line

	return
}
