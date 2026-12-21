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

type DeleteRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteRoleLogic {
	return &DeleteRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteRoleLogic) DeleteRole(id int64) error {
	r, err := l.svcCtx.RoleModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil
		}
		return err
	}
	r.Deleted = 1
	r.UpdateTime = time.Now()
	if err := l.svcCtx.RoleModel.Update(l.ctx, r); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
