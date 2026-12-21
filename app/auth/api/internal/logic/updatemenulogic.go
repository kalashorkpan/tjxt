// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateMenuLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateMenuLogic {
	return &UpdateMenuLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateMenuLogic) UpdateMenu(req *types.MenuDTO) error {
	if req.Id == 0 {
		return errcode.ErrParamIllegal
	}
	old, err := l.svcCtx.MenuModel.FindOne(l.ctx, req.Id)
	if err != nil {
		return err
	}
	old.HasChildren = int64(req.Type)
	old.Label = req.Name
	old.ParentId = req.ParentId
	old.Priority = int64(req.Order)
	old.UpdateTime = time.Now()
	if err := l.svcCtx.MenuModel.Update(l.ctx, old); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
