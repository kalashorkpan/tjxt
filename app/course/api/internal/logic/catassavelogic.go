// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/app/course/model"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type CatasSaveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCatasSaveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CatasSaveLogic {
	return &CatasSaveLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CatasSaveLogic) CatasSave(courseId int64, step int, req *types.CataSaveListDTO) error {
	// 全量覆盖：先删除旧草稿目录
	if err := l.svcCtx.CourseCatalogueDraftModel.DeleteByCourseId(l.ctx, courseId); err != nil {
		return errcode.ErrDbUpdate
	}
	now := time.Now()
	for _, item := range req.Items {
		c := &model.CourseCatalogueDraft{
			Id:        snowflake.Next(),
			Name:      item.Name,
			CourseId:  courseId,
			Type:      1, // 章；细化类型由上层传入，此处简化
			CIndex:    int64(item.Order),
			MediaId:   item.MediaId,
			CanUpdate: 1,
			CreateTime: now,
			UpdateTime: now,
			Deleted:    0,
		}
		if _, err := l.svcCtx.CourseCatalogueDraftModel.Insert(l.ctx, c); err != nil {
			return errcode.ErrDbSave
		}
	}
	// 更新课程草稿进度
	if draft, err := l.svcCtx.CourseDraftModel.FindOne(l.ctx, courseId); err == nil {
		if int64(step) > draft.Step {
			draft.Step = int64(step)
		}
		draft.UpdateTime = now
		_ = l.svcCtx.CourseDraftModel.Update(l.ctx, draft)
	}
	return nil
}
