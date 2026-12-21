package courseservicelogic

import (
	"context"

	"tianji/app/course/rpc/course"
	"tianji/app/course/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAllOfOneLevelLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetAllOfOneLevelLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAllOfOneLevelLogic {
	return &GetAllOfOneLevelLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询所有一级分类（对齐 Java CategoryServiceImpl.allOfOneLevel）。
func (l *GetAllOfOneLevelLogic) GetAllOfOneLevel(in *course.EmptyReq) (*course.GetAllOfOneLevelResp, error) {
	categories, err := l.svcCtx.CategoryModel.ListByLevel(l.ctx, 1)
	if err != nil {
		return nil, err
	}
	list := make([]*course.CategoryBasic, 0, len(categories))
	for _, c := range categories {
		list = append(list, &course.CategoryBasic{Id: c.Id, Name: c.Name})
	}
	return &course.GetAllOfOneLevelResp{List: list}, nil
}
