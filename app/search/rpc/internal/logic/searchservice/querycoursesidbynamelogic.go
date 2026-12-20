package searchservicelogic

import (
	"context"

	"tianji/app/search/rpc/internal/svc"
	"tianji/app/search/rpc/search"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCoursesIdByNameLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryCoursesIdByNameLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCoursesIdByNameLogic {
	return &QueryCoursesIdByNameLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据关键词查询课程id
func (l *QueryCoursesIdByNameLogic) QueryCoursesIdByName(in *search.QueryCoursesIdByNameReq) (*search.QueryCoursesIdByNameResp, error) {
	// todo: add your logic here and delete this line

	return &search.QueryCoursesIdByNameResp{}, nil
}
