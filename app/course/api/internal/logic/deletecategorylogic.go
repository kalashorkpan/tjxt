// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/course/api/internal/svc"
	"tianji/app/course/model"
	"tianji/pkg/errcode"
)

type DeleteCategoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCategoryLogic {
	return &DeleteCategoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteCategoryLogic) DeleteCategory(id int64) error {
	c, err := l.svcCtx.CategoryModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil
		}
		return err
	}
	c.Deleted = 1
	c.UpdateTime = time.Now()
	if err := l.svcCtx.CategoryModel.Update(l.ctx, c); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
