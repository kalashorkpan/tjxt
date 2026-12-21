// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/app/course/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCategoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCategoryLogic {
	return &GetCategoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCategoryLogic) GetCategory(id int64) (resp *types.CategoryInfoVO, err error) {
	c, err := l.svcCtx.CategoryModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, notFoundErr("分类不存在")
		}
		return nil, err
	}
	return &types.CategoryInfoVO{Id: c.Id, Name: c.Name, Level: int(c.Level)}, nil
}
