// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryNotePageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryNotePageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryNotePageLogic {
	return &QueryNotePageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryNotePageLogic) QueryNotePage(req *types.NotePageQuery) (resp *types.NotePageDTO, err error) {
	pageNo, pageSize := int64(req.PageNo), int64(req.PageSize)
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize
	userId := authctx.UserID(l.ctx)

	total, err := l.svcCtx.NoteModel.CountByCondition(l.ctx, userId, req.CourseId, req.Keyword, false)
	if err != nil {
		return nil, err
	}
	list, err := l.svcCtx.NoteModel.FindByPage(l.ctx, userId, req.CourseId, req.Keyword, false, offset, pageSize)
	if err != nil {
		return nil, err
	}

	vos := make([]types.NoteVO, 0, len(list))
	for _, n := range list {
		vos = append(vos, types.NoteVO{Id: n.Id, Content: n.Content.String, CourseId: n.CourseId})
	}
	return &types.NotePageDTO{Total: total, Pages: pages(total, pageSize), List: vos}, nil
}
