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
	// todo: add your logic here and delete this line

	return
}
