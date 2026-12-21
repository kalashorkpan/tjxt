// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetSubjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetSubjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSubjectLogic {
	return &GetSubjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetSubjectLogic) GetSubject(courseId int64) (resp []types.CataSimpleSubjectVO, err error) {
	// 先取课程的所有小节 id
	catas, err := l.svcCtx.CourseCatalogueDraftModel.ListByCourseId(l.ctx, courseId)
	if err != nil {
		return nil, err
	}
	cataIds := make([]int64, 0, len(catas))
	for _, c := range catas {
		cataIds = append(cataIds, c.Id)
	}
	rels, err := l.svcCtx.CourseCataSubjectDraftModel.ListByCataIds(l.ctx, cataIds)
	if err != nil {
		return nil, err
	}
	resp = make([]types.CataSimpleSubjectVO, 0, len(rels))
	for _, r := range rels {
		resp = append(resp, types.CataSimpleSubjectVO{CataId: r.CataId, SubjectId: r.SubjectId})
	}
	return resp, nil
}
