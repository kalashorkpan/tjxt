// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryStaffPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryStaffPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryStaffPageLogic {
	return &QueryStaffPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryStaffPageLogic) QueryStaffPage(req *types.UserPageQuery) (resp *types.StaffPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
