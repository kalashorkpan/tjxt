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

type UpdateRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateRoleLogic {
	return &UpdateRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateRoleLogic) UpdateRole(req *types.RoleDTO) error {
	if req.Id == 0 {
		return errcode.ErrParamIllegal
	}
	r, err := l.svcCtx.RoleModel.FindOne(l.ctx, req.Id)
	if err != nil {
		return err
	}
	r.Name = req.Name
	r.Code = req.Code
	r.UpdateTime = time.Now()
	if err := l.svcCtx.RoleModel.Update(l.ctx, r); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
