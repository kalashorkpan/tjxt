// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCateNameMapLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCateNameMapLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCateNameMapLogic {
	return &GetCateNameMapLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCateNameMapLogic) GetCateNameMap() (resp *types.CateNameMap, err error) {
	list, err := l.svcCtx.CategoryModel.ListAllByStatus(l.ctx, 0)
	if err != nil {
		return nil, err
	}
	m := make(map[int64]string, len(list))
	for _, c := range list {
		m[c.Id] = c.Name
	}
	return &types.CateNameMap{Map: m}, nil
}
