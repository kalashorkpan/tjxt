// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/app/course/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpShelfLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpShelfLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpShelfLogic {
	return &UpShelfLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpShelfLogic) UpShelf(req *types.CourseIdDTO) error {
	// 对齐 Java：草稿审核通过后发布，更新课程状态为已上架(2)
	draft, err := l.svcCtx.CourseDraftModel.FindOne(l.ctx, req.Id)
	if err != nil {
		return notFoundErr("课程草稿不存在")
	}
	// 若正式课程已存在则更新其状态，否则新建
	if course, e := l.svcCtx.CourseModel.FindOne(l.ctx, req.Id); e == nil {
		course.Status = 2
		course.UpdateTime = draft.UpdateTime
		if err := l.svcCtx.CourseModel.Update(l.ctx, course); err != nil {
			return err
		}
	} else {
		course := &model.Course{
			Id:           draft.Id,
			Name:         draft.Name,
			CourseType:   draft.CourseType,
			CoverUrl:     draft.CoverUrl,
			FirstCateId:  draft.FirstCateId,
			SecondCateId: draft.SecondCateId,
			ThirdCateId:  draft.ThirdCateId,
			Free:         draft.Free,
			Price:        draft.Price,
			Status:       2,
			PurchaseStartTime: draft.PurchaseStartTime,
			PurchaseEndTime:   draft.PurchaseEndTime,
			Score:        draft.Score,
			MediaDuration: sql.NullInt64{Int64: draft.MediaDuration, Valid: true},
			ValidDuration: draft.ValidDuration,
			SectionNum:    sql.NullInt64{Int64: draft.SectionNum, Valid: true},
			CreateTime:   draft.CreateTime,
			UpdateTime:   draft.UpdateTime,
		}
		if _, err := l.svcCtx.CourseModel.Insert(l.ctx, course); err != nil {
			return err
		}
	}
	return nil
}
