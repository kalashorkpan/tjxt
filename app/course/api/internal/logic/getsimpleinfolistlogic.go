// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetSimpleInfoListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetSimpleInfoListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSimpleInfoListLogic {
	return &GetSimpleInfoListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetSimpleInfoListLogic) GetSimpleInfoList(req *types.CourseSimpleInfoListDTO) (resp []types.CourseSimpleInfoDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
