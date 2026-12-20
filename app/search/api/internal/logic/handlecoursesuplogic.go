// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/search/api/internal/svc"
)

type HandleCoursesUpLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHandleCoursesUpLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandleCoursesUpLogic {
	return &HandleCoursesUpLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HandleCoursesUpLogic) HandleCoursesUp() error {
	// todo: add your logic here and delete this line

	return nil
}
