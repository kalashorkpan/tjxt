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
	list, err := l.svcCtx.CourseCatalogueModel.FindByIds(l.ctx, in.GetIds())
	if err != nil {
		return nil, err
	}

	resp := &course.BatchQueryCatalogueResp{
		List: make([]*course.CataSimpleInfo, 0, len(list)),
	}
	for _, c := range list {
		resp.List = append(resp.List, &course.CataSimpleInfo{
			Id:     c.Id,
			Name:   c.Name,
			CIndex: c.CIndex,
		})
	}
	return resp, nil
}
