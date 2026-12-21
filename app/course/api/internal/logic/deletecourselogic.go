// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/course/api/internal/svc"
	"tianji/app/course/model"
	"tianji/pkg/errcode"
)

type DeleteCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCourseLogic {
	return &DeleteCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteCourseLogic) DeleteCourse(id int64) error {
	draft, err := l.svcCtx.CourseDraftModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil
		}
		return err
	}
	draft.Deleted = 1
	if err := l.svcCtx.CourseDraftModel.Update(l.ctx, draft); err != nil {
		return errcode.ErrDbDelete
	}
	// 清理关联草稿数据
	_ = l.svcCtx.CourseCatalogueDraftModel.DeleteByCourseId(l.ctx, id)
	_ = l.svcCtx.CourseTeacherDraftModel.DeleteByCourseId(l.ctx, id)
	_ = l.svcCtx.CourseCataSubjectDraftModel.DeleteByCourseId(l.ctx, id)
	return nil
}
