// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserByIdsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryUserByIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserByIdsLogic {
	return &QueryUserByIdsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryUserByIds 批量查询用户。
func (l *QueryUserByIdsLogic) QueryUserByIds(req *types.IdsReq) (resp []types.UserDTO, err error) {
	users, err := l.svcCtx.UserModel.FindByIds(l.ctx, req.Ids)
	if err != nil {
		return nil, err
	}
	resp = make([]types.UserDTO, 0, len(users))
	for _, u := range users {
		resp = append(resp, types.UserDTO{
			Id:        u.Id,
			Username:  u.Username,
			CellPhone: u.CellPhone,
			Status:    int(u.Status),
			Type:      int(u.Type),
		})
	}
	return resp, nil
}
