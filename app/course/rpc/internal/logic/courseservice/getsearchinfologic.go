package courseservicelogic

import (
	"context"

	"tianji/app/course/rpc/course"
	"tianji/app/course/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetSearchInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetSearchInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSearchInfoLogic {
	return &GetSearchInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询课程搜索信息
func (l *GetSearchInfoLogic) GetSearchInfo(in *course.GetSearchInfoReq) (*course.GetSearchInfoResp, error) {
	// todo: add your logic here and delete this line

	return &course.GetSearchInfoResp{}, nil
}
