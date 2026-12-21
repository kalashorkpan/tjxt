// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/model"
	"tianji/pkg/errcode"
)

type DeleteMenuLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteMenuLogic {
	return &DeleteMenuLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteMenuLogic) DeleteMenu(id int64) error {
	menu, err := l.svcCtx.MenuModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil
		}
		return err
	}
	menu.Deleted = 1
	menu.UpdateTime = time.Now()
	if err := l.svcCtx.MenuModel.Update(l.ctx, menu); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
