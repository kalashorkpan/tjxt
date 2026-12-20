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

// 查询所有一级分类
func (l *GetAllOfOneLevelLogic) GetAllOfOneLevel(in *course.EmptyReq) (*course.GetAllOfOneLevelResp, error) {
	// todo: add your logic here and delete this line

	return &course.GetAllOfOneLevelResp{}, nil
}
