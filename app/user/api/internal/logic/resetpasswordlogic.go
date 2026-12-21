// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/model"
	"tianji/pkg/crypto"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResetPasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewResetPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetPasswordLogic {
	return &ResetPasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 默认重置密码（对齐 Java，重置为固定默认密码）。
const defaultPassword = "123456"

// ResetPassword 重置用户密码为默认密码。
func (l *ResetPasswordLogic) ResetPassword(idStr string) error {
	id, err := strconv.ParseInt(idStr, 10, 64)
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
	hash, err := crypto.HashPassword(defaultPassword)
	if err != nil {
		return err
	}
	u.Password = hash
	if err := l.svcCtx.UserModel.Update(l.ctx, u); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
