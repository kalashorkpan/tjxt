// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QuerySectionInfoByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuerySectionInfoByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuerySectionInfoByIdLogic {
	return &QuerySectionInfoByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuerySectionInfoByIdLogic) QuerySectionInfoById() (resp *types.CataSimpleInfoVO, err error) {
	// todo: add your logic here and delete this line

	return
}
