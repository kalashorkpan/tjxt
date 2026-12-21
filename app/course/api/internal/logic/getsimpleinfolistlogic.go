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
	list, err := l.svcCtx.CourseModel.FindByIds(l.ctx, req.Ids)
	if err != nil {
		return nil, err
	}
	resp = make([]types.CourseSimpleInfoDTO, 0, len(list))
	for _, c := range list {
		resp = append(resp, types.CourseSimpleInfoDTO{Id: c.Id, Name: c.Name})
	}
	return resp, nil
}
