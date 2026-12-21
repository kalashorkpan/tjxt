// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CatasIndexListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCatasIndexListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CatasIndexListLogic {
	return &CatasIndexListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CatasIndexListLogic) CatasIndexList(courseId int64) (resp []types.CataSimpleInfoVO, err error) {
	list, err := l.svcCtx.CourseCatalogueDraftModel.ListByCourseId(l.ctx, courseId)
	if err != nil {
		return nil, err
	}
	resp = make([]types.CataSimpleInfoVO, 0, len(list))
	for _, c := range list {
		resp = append(resp, types.CataSimpleInfoVO{Id: c.Id, Name: c.Name})
	}
	return resp, nil
}
