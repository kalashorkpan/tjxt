// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"
	"time"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePrivilegeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdatePrivilegeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePrivilegeLogic {
	return &UpdatePrivilegeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdatePrivilegeLogic) UpdatePrivilege(req *types.PrivilegeDTO) (resp *types.PrivilegeDTO, err error) {
	if req.Id == 0 {
		return nil, errcode.ErrParamIllegal
	}
	p, err := l.svcCtx.PrivilegeModel.FindOne(l.ctx, req.Id)
	if err != nil {
		return nil, err
	}
	p.Intro = req.Name
	p.MenuId = sql.NullInt64{Int64: req.MenuId, Valid: req.MenuId > 0}
	p.UpdateTime = time.Now()
	if err := l.svcCtx.PrivilegeModel.Update(l.ctx, p); err != nil {
		return nil, errcode.ErrDbUpdate
	}
	dto := privilegeToDTO(p)
	return &dto, nil
}
