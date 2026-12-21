package userservicelogic

import (
	"context"

	"tianji/app/user/model"
	"tianji/app/user/rpc/internal/svc"
	"tianji/app/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserByIdLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryUserByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserByIdLogic {
	return &QueryUserByIdLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据id查询单个用户信息（对齐 Java UserServiceImpl.queryUserById）。
func (l *QueryUserByIdLogic) QueryUserById(in *user.QueryUserByIdReq) (*user.QueryUserByIdResp, error) {
	u, err := l.svcCtx.UserModel.FindOne(l.ctx, in.GetId())
	if err != nil {
		if err == model.ErrNotFound {
			return &user.QueryUserByIdResp{}, nil
		}
		return nil, err
	}

	dto := &user.UserDTO{
		Id:        u.Id,
		Username:  u.Username,
		CellPhone: u.CellPhone,
		Status:    int32(u.Status),
		Type:      int32(u.Type),
	}

	// 补充 user_detail 的讲师详情字段
	if detail, err := l.svcCtx.UserDetail.FindOne(l.ctx, u.Id); err == nil {
		dto.Name = detail.Name
		dto.Icon = detail.Icon.String
		dto.Job = detail.Job.String
		dto.Intro = detail.Intro.String
		dto.Photo = detail.Photo.String
		dto.RoleId = detail.RoleId
	}

	return &user.QueryUserByIdResp{User: dto}, nil
}
