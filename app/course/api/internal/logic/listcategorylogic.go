// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCategoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCategoryLogic {
	return &ListCategoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListCategoryLogic) ListCategory(req *types.CategoryListDTO) (resp []types.CategoryVO, err error) {
	list, err := l.svcCtx.CategoryModel.ListAllByStatus(l.ctx, 0) // 0=全部（不过滤状态）
	if err != nil {
		return nil, err
	}
	// 简单分页
	pageNo, pageSize := req.PageNo, req.PageSize
	if pageNo < 1 {
		pageNo = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	start := (pageNo - 1) * pageSize
	if start >= len(list) {
		return []types.CategoryVO{}, nil
	}
	end := start + pageSize
	if end > len(list) {
		end = len(list)
	}
	return categoryToVOs(list[start:end]), nil
}
