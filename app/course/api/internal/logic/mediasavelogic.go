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

type MediaSaveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMediaSaveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MediaSaveLogic {
	return &MediaSaveLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MediaSaveLogic) MediaSave(courseId int64, req *types.CourseMediaListDTO) error {
	// 按目录 id 更新媒资信息（草稿目录）
	for _, item := range req.Items {
		c, err := l.svcCtx.CourseCatalogueDraftModel.FindOne(l.ctx, item.CataId)
		if err != nil {
			continue
		}
		c.MediaId = item.MediaId
		if item.Order > 0 {
			c.CIndex = int64(item.Order)
		}
		c.UpdateTime = time.Now()
		if err := l.svcCtx.CourseCatalogueDraftModel.Update(l.ctx, c); err != nil {
			return errcode.ErrDbUpdate
		}
	}
	// 更新课程草稿进度到 3
	if draft, err := l.svcCtx.CourseDraftModel.FindOne(l.ctx, courseId); err == nil {
		if draft.Step < 3 {
			draft.Step = 3
			draft.UpdateTime = time.Now()
			_ = l.svcCtx.CourseDraftModel.Update(l.ctx, draft)
		}
	}
	return nil
}
