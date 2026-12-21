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

type QueryUserByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryUserByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserByIdLogic {
	return &QueryUserByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryUserById 查询单个用户。
func (l *QueryUserByIdLogic) QueryUserById(idStr string) (resp *types.UserDTO, err error) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return nil, errcode.ErrParamIllegal
	}
	u, err := l.svcCtx.UserModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errcode.ErrUserNotExists
		}
		return nil, err
	}
	return &types.UserDTO{
		Id:        u.Id,
		Username:  u.Username,
		CellPhone: u.CellPhone,
		Status:    int(u.Status),
		Type:      int(u.Type),
	}, nil
}
