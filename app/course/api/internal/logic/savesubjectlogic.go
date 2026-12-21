// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"
	"time"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/app/course/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveSubjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveSubjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveSubjectLogic {
	return &SaveSubjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveSubjectLogic) SaveSubject(courseId int64, req *types.CataSubjectListDTO) error {
	// 全量覆盖：先删除旧的题目关系
	if err := l.svcCtx.CourseCataSubjectDraftModel.DeleteByCourseId(l.ctx, courseId); err != nil {
		return errcode.ErrDbUpdate
	}
	for _, item := range req.Items {
		rel := &model.CourseCataSubjectDraft{
			CourseId:  sql.NullInt64{Int64: courseId, Valid: true},
			CataId:    item.CataId,
			SubjectId: item.SubjectId,
		}
		if _, err := l.svcCtx.CourseCataSubjectDraftModel.Insert(l.ctx, rel); err != nil {
			return errcode.ErrDbSave
		}
	}
	// 更新课程草稿进度到 4
	if draft, err := l.svcCtx.CourseDraftModel.FindOne(l.ctx, courseId); err == nil {
		if draft.Step < 4 {
			draft.Step = 4
			draft.UpdateTime = time.Now()
			_ = l.svcCtx.CourseDraftModel.Update(l.ctx, draft)
		}
	}
	return nil
}
