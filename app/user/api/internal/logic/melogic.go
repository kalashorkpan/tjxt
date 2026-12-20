package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"
	"tianji/pkg/authctx"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type MeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MeLogic {
	return &MeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Me 查询当前登录用户信息，对齐 Java UserServiceImpl.myInfo
func (l *MeLogic) Me() (*types.UserDetailVO, error) {
	uid := authctx.UserID(l.ctx)
	if uid == 0 {
		return nil, errcode.ErrUserIdNotExists
	}

	// 查询基础用户
	u, err := l.svcCtx.UserModel.FindOne(l.ctx, uid)
	if err != nil {
		return nil, errcode.ErrUserNotExists
	}

	// 查询详情（可能存在为空的情况，如刚注册学员未建详情）
	vo := &types.UserDetailVO{
		Id:        u.Id,
		Username:  u.Username,
		CellPhone: u.CellPhone,
		Type:      int(u.Type),
	}
	if d, err := l.svcCtx.UserDetail.FindOne(l.ctx, uid); err == nil {
		vo.Name = d.Name
		vo.Icon = d.Icon.String
	}
	return vo, nil
}
