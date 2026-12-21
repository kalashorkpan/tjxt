package userservicelogic

import (
	"context"

	"tianji/app/user/rpc/internal/svc"
	"tianji/app/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryUserByIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryUserByIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserByIdsLogic {
	return &QueryUserByIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// QueryUserByIds 批量查询用户信息（含 user_detail 的讲师详情字段）。
// 对齐 Java UserServiceImpl.queryUserByIds。
func (l *QueryUserByIdsLogic) QueryUserByIds(in *user.QueryUserByIdsReq) (*user.QueryUserByIdsResp, error) {
	if len(in.Ids) == 0 {
		return &user.QueryUserByIdsResp{Users: []*user.UserDTO{}}, nil
	}

	// 1. 查询用户基础信息
	users, err := l.svcCtx.UserModel.FindByIds(l.ctx, in.Ids)
	if err != nil {
		return nil, err
	}

	// 2. 查询用户详情（讲师详情字段）
	details, err := l.svcCtx.UserDetail.FindByIds(l.ctx, in.Ids)
	if err != nil {
		return nil, err
	}
	detailMap := make(map[int64]*userDetailInfo, len(details))
	for _, d := range details {
		detailMap[d.Id] = &userDetailInfo{
			Name:   d.Name,
			Icon:   d.Icon.String,
			Job:    d.Job.String,
			Intro:  d.Intro.String,
			Photo:  d.Photo.String,
			RoleId: d.RoleId,
		}
	}

	// 3. 组装
	result := make([]*user.UserDTO, 0, len(users))
	for _, u := range users {
		dto := &user.UserDTO{
			Id:        u.Id,
			Username:  u.Username,
			CellPhone: u.CellPhone,
			Status:    int32(u.Status),
			Type:      int32(u.Type),
		}
		if d, ok := detailMap[u.Id]; ok {
			dto.Name = d.Name
			dto.Icon = d.Icon
			dto.Job = d.Job
			dto.Intro = d.Intro
			dto.Photo = d.Photo
			dto.RoleId = d.RoleId
		}
		result = append(result, dto)
	}

	return &user.QueryUserByIdsResp{Users: result}, nil
}

// userDetailInfo 讲师详情字段的中间结构
type userDetailInfo struct {
	Name   string
	Icon   string
	Job    string
	Intro  string
	Photo  string
	RoleId int64
}
