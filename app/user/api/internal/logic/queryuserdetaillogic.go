package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"
	"tianji/pkg/crypto"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryUserDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserDetailLogic {
	return &QueryUserDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryUserDetail 登录，对齐 Java UserServiceImpl.queryUserDetail + loginByPw
// 流程：查用户（手机号）→ 校验禁用 → bcrypt 校验密码 → 组装登录信息
func (l *QueryUserDetailLogic) QueryUserDetail(req *types.LoginFormDTO) (*types.LoginUserDTO, error) {
	// 1. 参数校验
	if req.CellPhone == "" {
		return nil, errcode.ErrInvalidUn
	}

	// 2. 查询用户
	u, err := l.svcCtx.UserModel.FindOneByCellPhone(l.ctx, req.CellPhone)
	if err != nil {
		return nil, errcode.ErrInvalidUnOrPw
	}

	// 3. 校验禁用
	if u.Status == 0 {
		return nil, errcode.ErrUserFrozen
	}

	// 4. 校验密码
	if !crypto.CheckPassword(req.Password, u.Password) {
		return nil, errcode.ErrInvalidUnOrPw
	}

	// 5. 组装登录信息（roleId 后续通过 detail 或 auth 服务补）
	return &types.LoginUserDTO{
		UserId:   u.Id,
		Username: u.Username,
		Type:     int(u.Type),
	}, nil
}
