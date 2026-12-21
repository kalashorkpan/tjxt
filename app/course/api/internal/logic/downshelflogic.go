// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/pkg/errcode"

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
	course, err := l.svcCtx.CourseModel.FindOne(l.ctx, req.Id)
	if err != nil {
		return notFoundErr("课程不存在")
	}
	course.Status = 3 // 下架
	course.UpdateTime = time.Now()
	if err := l.svcCtx.CourseModel.Update(l.ctx, course); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
