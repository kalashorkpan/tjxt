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

type SaveBaseInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveBaseInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveBaseInfoLogic {
	return &SaveBaseInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveBaseInfoLogic) SaveBaseInfo(req *types.CourseBaseInfoSaveDTO) (resp *types.CourseSaveVO, err error) {
	now := time.Now()
	var courseId int64

	if req.Id > 0 {
		// 更新已有草稿
		draft, e := l.svcCtx.CourseDraftModel.FindOne(l.ctx, req.Id)
		if e != nil {
			return nil, e
		}
		draft.Name = req.Name
		draft.FirstCateId = req.Category
		draft.Price = int64(req.Price * 100) // 元转分
		draft.CoverUrl = req.CoverUrl
		draft.UpdateTime = now
		if draft.Step < 1 {
			draft.Step = 1
		}
		if e := l.svcCtx.CourseDraftModel.Update(l.ctx, draft); e != nil {
			return nil, errcode.ErrDbUpdate
		}
		courseId = req.Id
	} else {
		// 新建课程草稿
		draft := &model.CourseDraft{
			Id:          snowflake.Next(),
			Name:        req.Name,
			CourseType:  2, // 录播课
			CoverUrl:    req.CoverUrl,
			FirstCateId: req.Category,
			Price:       int64(req.Price * 100),
			TemplateType: 1,
			Status:      0, // 待上架
			PurchaseEndTime: time.Now().AddDate(1, 0, 0),
			Step:        1,
			ValidDuration: 12,
			CreateTime:  now,
			UpdateTime:  now,
			Deleted:     0,
		}
		result, e := l.svcCtx.CourseDraftModel.Insert(l.ctx, draft)
		if e != nil {
			return nil, errcode.ErrDbSave
		}
		courseId, _ = result.LastInsertId()
		if courseId == 0 {
			courseId = draft.Id
		}
	}

	// 保存课程内容（介绍）：查找或新建
	if content, e := l.svcCtx.CourseContentDraftModel.FindOne(l.ctx, courseId); e == nil {
		content.CourseIntroduce = req.Intro
		content.UpdateTime = now
		_ = l.svcCtx.CourseContentDraftModel.Update(l.ctx, content)
	} else {
		content := &model.CourseContentDraft{
			Id:              snowflake.Next(),
			CourseIntroduce: req.Intro,
			CreateTime:      now,
			UpdateTime:      now,
			Deleted:         0,
		}
		// 课程内容表 id 即课程 id（对齐 Java 实现）
		content.Id = courseId
		_, _ = l.svcCtx.CourseContentDraftModel.Insert(l.ctx, content)
	}

	return &types.CourseSaveVO{Id: courseId}, nil
}
