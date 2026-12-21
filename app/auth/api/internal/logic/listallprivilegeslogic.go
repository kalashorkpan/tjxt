// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/auth/api/internal/svc"
	"tianji/app/auth/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAllPrivilegesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListAllPrivilegesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAllPrivilegesLogic {
	return &ListAllPrivilegesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListAllPrivilegesLogic) ListAllPrivileges(req *types.PageQuery) (resp *types.PrivilegePageDTO, err error) {
	list, err := l.svcCtx.PrivilegeModel.FindByPage(l.ctx, req.PageNo, req.PageSize)
	if err != nil {
		return nil, err
	}
	total, err := l.svcCtx.PrivilegeModel.Count(l.ctx)
	if err != nil {
		return nil, err
	}
	dtoList := make([]types.PrivilegeDTO, 0, len(list))
	for _, p := range list {
		dtoList = append(dtoList, privilegeToDTO(p))
	}
	return &types.PrivilegePageDTO{
		Total: total,
		Pages: pages(total, int64(req.PageSize)),
		List:  dtoList,
	}, nil
}
