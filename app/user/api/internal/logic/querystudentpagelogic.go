// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryStudentPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryStudentPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryStudentPageLogic {
	return &QueryStudentPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryStudentPage 分页查询学员（type=2）。
func (l *QueryStudentPageLogic) QueryStudentPage(req *types.UserPageQuery) (resp *types.StudentPageDTO, err error) {
	if req.PageNo < 1 {
		req.PageNo = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	offset := int64((req.PageNo - 1) * req.PageSize)
	limit := int64(req.PageSize)

	users, err := l.svcCtx.UserModel.FindByPage(l.ctx, 2, req.Keyword, offset, limit)
	if err != nil {
		return nil, err
	}
	total, err := l.svcCtx.UserModel.CountByCondition(l.ctx, 2, req.Keyword)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.Id)
	}
	details, _ := l.svcCtx.UserDetail.FindByIds(l.ctx, ids)
	nameMap := make(map[int64]string, len(details))
	for _, d := range details {
		nameMap[d.Id] = d.Name
	}

	list := make([]types.StudentPageVO, 0, len(users))
	for _, u := range users {
		list = append(list, types.StudentPageVO{
			Id:       u.Id,
			Username: u.Username,
			Name:     nameMap[u.Id],
		})
	}
	pages := (total + limit - 1) / limit
	return &types.StudentPageDTO{Total: total, Pages: pages, List: list}, nil
}
