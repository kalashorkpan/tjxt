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

type QueryUserTypeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryUserTypeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserTypeLogic {
	return &QueryUserTypeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryUserType 查询用户类型。
func (l *QueryUserTypeLogic) QueryUserType(idStr string) (resp int, err error) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, errcode.ErrParamIllegal
	}
	u, err := l.svcCtx.UserModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return 0, errcode.ErrUserNotExists
		}
		return 0, err
	}
	return int(u.Type), nil
}
