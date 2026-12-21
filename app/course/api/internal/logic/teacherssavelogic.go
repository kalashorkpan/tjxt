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

	"github.com/zeromicro/go-zero/core/logx"
)

type TeachersSaveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTeachersSaveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TeachersSaveLogic {
	return &TeachersSaveLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TeachersSaveLogic) TeachersSave(req *types.CourseTeacherSaveDTO) error {
	// 追加讲师关系到草稿（先清后写简化为单条新增）
	now := time.Now()
	isShow := int64(0)
	if req.IsLead {
		isShow = 1
	}
	t := &model.CourseTeacherDraft{
		CourseId:  req.CourseId,
		TeacherId: req.TeacherId,
		IsShow:    isShow,
		CIndex:    now.Unix(),
		CreateTime: now,
		UpdateTime: now,
		Deleted:    0,
	}
	if _, err := l.svcCtx.CourseTeacherDraftModel.Insert(l.ctx, t); err != nil {
		return errcode.ErrDbSave
	}
	// 更新进度到 5
	if draft, err := l.svcCtx.CourseDraftModel.FindOne(l.ctx, req.CourseId); err == nil {
		if draft.Step < 5 {
			draft.Step = 5
			draft.UpdateTime = now
			_ = l.svcCtx.CourseDraftModel.Update(l.ctx, draft)
		}
	}
	return nil
}
