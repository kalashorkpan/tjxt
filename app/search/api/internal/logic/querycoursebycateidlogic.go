// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/search/api/internal/svc"
	"tianji/app/search/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCourseByCateIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryCourseByCateIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCourseByCateIdLogic {
	return &QueryCourseByCateIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryCourseByCateIdLogic) QueryCourseByCateId() (resp []types.CourseVO, err error) {
	// todo: add your logic here and delete this line

	return
}
