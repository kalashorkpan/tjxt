// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BatchQueryCatalogueLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBatchQueryCatalogueLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BatchQueryCatalogueLogic {
	return &BatchQueryCatalogueLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BatchQueryCatalogueLogic) BatchQueryCatalogue(req *types.IdsReq) (resp []types.CataSimpleInfoVO, err error) {
	list, err := l.svcCtx.CourseCatalogueModel.FindByIds(l.ctx, req.Ids)
	if err != nil {
		return nil, err
	}
	resp = make([]types.CataSimpleInfoVO, 0, len(list))
	for _, c := range list {
		resp = append(resp, cataSimpleToVO(c))
	}
	return resp, nil
}
