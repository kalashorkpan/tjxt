// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DownShelfLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDownShelfLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DownShelfLogic {
	return &DownShelfLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DownShelfLogic) DownShelf(req *types.CourseIdDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
