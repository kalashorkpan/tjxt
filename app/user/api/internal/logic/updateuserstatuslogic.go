// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateUserStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserStatusLogic {
	return &UpdateUserStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UpdateUserStatus 更新用户状态。
func (l *UpdateUserStatusLogic) UpdateUserStatus(idStr, statusStr string) error {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return errcode.ErrParamIllegal
	}
	status, err := strconv.ParseInt(statusStr, 10, 64)
	if err != nil {
		return errcode.ErrParamIllegal
	}
	u, err := l.svcCtx.UserModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.ErrUserNotExists
		}
		return err
	}
	u.Status = status
	if err := l.svcCtx.UserModel.Update(l.ctx, u); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
