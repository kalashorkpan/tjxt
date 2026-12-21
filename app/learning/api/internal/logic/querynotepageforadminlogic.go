// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/learning/api/internal/svc"
	"tianji/app/learning/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryNotePageForAdminLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryNotePageForAdminLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryNotePageForAdminLogic {
	return &QueryNotePageForAdminLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryNotePageForAdminLogic) QueryNotePageForAdmin(req *types.NoteAdminPageQuery) (resp *types.NoteAdminPageDTO, err error) {
	pageNo, pageSize := int64(req.PageNo), int64(req.PageSize)
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (pageNo - 1) * pageSize

	total, err := l.svcCtx.NoteModel.CountByCondition(l.ctx, 0, 0, req.Keyword, true)
	if err != nil {
		return nil, err
	}
	list, err := l.svcCtx.NoteModel.FindByPage(l.ctx, 0, 0, req.Keyword, true, offset, pageSize)
	if err != nil {
		return nil, err
	}

	vos := make([]types.NoteAdminVO, 0, len(list))
	for _, n := range list {
		vos = append(vos, types.NoteAdminVO{Id: n.Id, Hidden: n.Hidden == 1})
	}
	return &types.NoteAdminPageDTO{Total: total, Pages: pages(total, pageSize), List: vos}, nil
}
