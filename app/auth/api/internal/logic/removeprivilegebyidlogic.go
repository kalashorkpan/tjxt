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

type RemovePrivilegeByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRemovePrivilegeByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemovePrivilegeByIdLogic {
	return &RemovePrivilegeByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RemovePrivilegeByIdLogic) RemovePrivilegeById(id int64) error {
	p, err := l.svcCtx.PrivilegeModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil
		}
		return err
	}
	p.Deleted = 1
	p.UpdateTime = time.Now()
	if err := l.svcCtx.PrivilegeModel.Update(l.ctx, p); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
