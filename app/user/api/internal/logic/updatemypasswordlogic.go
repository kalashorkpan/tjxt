// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"
	"tianji/app/user/model"
	"tianji/pkg/crypto"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateMyPasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateMyPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateMyPasswordLogic {
	return &UpdateMyPasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UpdateMyPassword 学员修改密码（手机号 + 新密码）。
func (l *UpdateMyPasswordLogic) UpdateMyPassword(req *types.StudentFormDTO) error {
	u, err := l.svcCtx.UserModel.FindOneByCellPhone(l.ctx, req.CellPhone)
	if err != nil {
		if err == model.ErrNotFound {
			return errcode.ErrPhoneNotExists
		}
		return err
	}
	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		return err
	}
	u.Password = hash
	if err := l.svcCtx.UserModel.Update(l.ctx, u); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
