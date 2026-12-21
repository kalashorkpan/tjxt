// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"
	"tianji/app/user/model"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UpdateUser 更新用户。
func (l *UpdateUserLogic) UpdateUser(idStr string, req *types.UserDTO) error {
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
	if req.Username != "" {
		u.Username = req.Username
	}
	if req.CellPhone != "" {
		u.CellPhone = req.CellPhone
	}
	if req.Type != 0 {
		u.Type = int64(req.Type)
	}
	if err := l.svcCtx.UserModel.Update(l.ctx, u); err != nil {
		return errcode.ErrDbUpdate
	}
	return nil
}
