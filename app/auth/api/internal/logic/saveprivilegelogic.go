// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"database/sql"
	"time"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"
	"tianji/app/auth/model"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type SavePrivilegeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSavePrivilegeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SavePrivilegeLogic {
	return &SavePrivilegeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SavePrivilegeLogic) SavePrivilege(req *types.PrivilegeDTO) (resp *types.PrivilegeDTO, err error) {
	now := time.Now()
	p := &model.Privilege{
		Id:         snowflake.Next(),
		MenuId:     sql.NullInt64{Int64: req.MenuId, Valid: req.MenuId > 0},
		Intro:      req.Name,
		CreateTime: now,
		UpdateTime: now,
		Deleted:    0,
	}
	if _, err := l.svcCtx.PrivilegeModel.Insert(l.ctx, p); err != nil {
		return nil, errcode.ErrDbSave
	}
	dto := privilegeToDTO(p)
	return &dto, nil
}
