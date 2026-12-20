package courseservicelogic

import (
	"context"

	"tianji/app/course/rpc/course"
	"tianji/app/course/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type BatchQueryCatalogueLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewBatchQueryCatalogueLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BatchQueryCatalogueLogic {
	return &BatchQueryCatalogueLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 批量查询目录
func (l *BatchQueryCatalogueLogic) BatchQueryCatalogue(in *course.BatchQueryCatalogueReq) (*course.BatchQueryCatalogueResp, error) {
	// todo: add your logic here and delete this line

	return &course.BatchQueryCatalogueResp{}, nil
}
