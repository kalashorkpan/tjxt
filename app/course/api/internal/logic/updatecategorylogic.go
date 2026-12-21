// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateCategoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCategoryLogic {
	return &UpdateCategoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateCategoryLogic) UpdateCategory(req *types.CategoryUpdateDTO) error {
	c, err := l.svcCtx.CategoryModel.FindOne(l.ctx, req.Id)
	if err != nil {
		return err
	}
	if req.Name != "" {
		c.Name = req.Name
	}
	if req.Order > 0 {
		c.Priority = int64(req.Order)
	}
	c.UpdateTime = time.Now()
	if err := l.svcCtx.CategoryModel.Update(l.ctx, c); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
