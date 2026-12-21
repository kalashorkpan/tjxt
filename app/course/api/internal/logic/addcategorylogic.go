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

	"github.com/zeromicro/go-zero/core/logx"
)

type AddCategoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddCategoryLogic {
	return &AddCategoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddCategoryLogic) AddCategory(req *types.CategoryAddDTO) error {
	now := time.Now()
	c := &model.Category{
		Name:       req.Name,
		ParentId:   req.ParentId,
		Level:      int64(req.Level),
		Priority:   int64(req.Order),
		Status:     1,
		CreateTime: now,
		UpdateTime: now,
		Deleted:    0,
	}
	if _, err := l.svcCtx.CategoryModel.Insert(l.ctx, c); err != nil {
		return errcode.ErrDbSave
	}
	return nil
}
