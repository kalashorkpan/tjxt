// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"
	"tianji/app/user/model"
	"tianji/pkg/authctx"
	"tianji/pkg/crypto"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateCurrentUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateCurrentUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCurrentUserLogic {
	return &UpdateCurrentUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UpdateCurrentUser 更新当前登录用户信息（用户名/手机号/密码）。
func (l *UpdateCurrentUserLogic) UpdateCurrentUser(req *types.UserFormDTO) error {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return errcode.ErrUnauthorized
	}
	u, err := l.svcCtx.UserModel.FindOne(l.ctx, userId)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.ErrUserNotExists
		}
		return err
	}
	if req.Username != "" {
		u.Username = req.Username
	}
	if req.CellPhone != "" {
		u.CellPhone = req.CellPhone
	}
	if req.OldPassword != "" && req.NewPassword != "" {
		if !crypto.CheckPassword(req.OldPassword, u.Password) {
			return errcode.New("原密码错误")
		}
		hash, err := crypto.HashPassword(req.NewPassword)
		if err != nil {
			return err
		}
		u.Password = hash
	}
	if err := l.svcCtx.UserModel.Update(l.ctx, u); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
