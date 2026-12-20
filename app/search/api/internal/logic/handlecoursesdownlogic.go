// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/search/api/internal/svc"
)

type HandleCoursesDownLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHandleCoursesDownLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandleCoursesDownLogic {
	return &HandleCoursesDownLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HandleCoursesDownLogic) HandleCoursesDown() error {
	// todo: add your logic here and delete this line

	return nil
}
