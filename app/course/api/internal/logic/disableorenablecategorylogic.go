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

type DisableOrEnableCategoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDisableOrEnableCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DisableOrEnableCategoryLogic {
	return &DisableOrEnableCategoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DisableOrEnableCategoryLogic) DisableOrEnableCategory(req *types.CategoryDisableOrEnableDTO) error {
	c, err := l.svcCtx.CategoryModel.FindOne(l.ctx, req.Id)
	if err != nil {
		return err
	}
	c.Status = int64(req.Status)
	c.UpdateTime = time.Now()
	if err := l.svcCtx.CategoryModel.Update(l.ctx, c); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
