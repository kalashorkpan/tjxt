package userservicelogic

import (
	"context"

	"tianji/app/user/model"
	"tianji/app/user/rpc/internal/svc"
	"tianji/app/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserTypeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryUserTypeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserTypeLogic {
	return &QueryUserTypeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询用户类型（对齐 Java UserServiceImpl.queryUserType）。
func (l *QueryUserTypeLogic) QueryUserType(in *user.QueryUserTypeReq) (*user.QueryUserTypeResp, error) {
	u, err := l.svcCtx.UserModel.FindOne(l.ctx, in.GetId())
	if err != nil {
		if err == model.ErrNotFound {
			return &user.QueryUserTypeResp{}, nil
		}
		return nil, err
	}
	return &user.QueryUserTypeResp{Type: int32(u.Type)}, nil
}
