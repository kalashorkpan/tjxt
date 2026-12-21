// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryTeacherPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryTeacherPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryTeacherPageLogic {
	return &QueryTeacherPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryTeacherPage 分页查询老师（type=3）。
func (l *QueryTeacherPageLogic) QueryTeacherPage(req *types.UserPageQuery) (resp *types.TeacherPageDTO, err error) {
	if req.PageNo < 1 {
		req.PageNo = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	offset := int64((req.PageNo - 1) * req.PageSize)
	limit := int64(req.PageSize)

	users, err := l.svcCtx.UserModel.FindByPage(l.ctx, 3, req.Keyword, offset, limit)
	if err != nil {
		return nil, err
	}
	total, err := l.svcCtx.UserModel.CountByCondition(l.ctx, 3, req.Keyword)
	if err != nil {
		return nil, err
	}

	// 查询详情（name/job）
	ids := make([]int64, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.Id)
	}
	details, _ := l.svcCtx.UserDetail.FindByIds(l.ctx, ids)
	detailMap := make(map[int64]string, len(details))
	jobMap := make(map[int64]string, len(details))
	for _, d := range details {
		detailMap[d.Id] = d.Name
		jobMap[d.Id] = d.Job.String
	}

	list := make([]types.TeacherPageVO, 0, len(users))
	for _, u := range users {
		list = append(list, types.TeacherPageVO{
			Id:       u.Id,
			Username: u.Username,
			Name:     detailMap[u.Id],
			Job:      jobMap[u.Id],
		})
	}
	pages := (total + limit - 1) / limit
	return &types.TeacherPageDTO{Total: total, Pages: pages, List: list}, nil
}
