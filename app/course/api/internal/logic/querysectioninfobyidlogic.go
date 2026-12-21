// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/app/course/model"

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

func (l *QuerySectionInfoByIdLogic) QuerySectionInfoById(id int64) (resp *types.CataSimpleInfoVO, err error) {
	c, err := l.svcCtx.CourseCatalogueModel.FindOne(l.ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, notFoundErr("目录不存在")
		}
		return nil, err
	}
	vo := cataSimpleToVO(c)
	return &vo, nil
}
