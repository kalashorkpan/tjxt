// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"time"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"
	"tianji/app/auth/model"
	"tianji/pkg/errcode"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveMenuLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveMenuLogic {
	return &SaveMenuLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveMenuLogic) SaveMenu(req *types.MenuDTO) error {
	now := time.Now()
	menu := &model.Menu{
		Id:          snowflake.Next(),
		ParentId:    req.ParentId,
		HasChildren: int64(req.Type),
		Label:       req.Name,
		Priority:    int64(req.Order),
		CreateTime:  now,
		UpdateTime:  now,
		Deleted:     0,
	}
	if _, err := l.svcCtx.MenuModel.Insert(l.ctx, menu); err != nil {
		return errcode.ErrDbSave
	}
	return nil
}
