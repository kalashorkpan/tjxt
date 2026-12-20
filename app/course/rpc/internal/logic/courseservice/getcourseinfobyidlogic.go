package courseservicelogic

import (
	"context"

	"tianji/app/course/rpc/course"
	"tianji/app/course/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCourseInfoByIdLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCourseInfoByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCourseInfoByIdLogic {
	return &GetCourseInfoByIdLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询课程完整信息
func (l *GetCourseInfoByIdLogic) GetCourseInfoById(in *course.GetCourseInfoByIdReq) (*course.GetCourseInfoByIdResp, error) {
	// todo: add your logic here and delete this line

	return &course.GetCourseInfoByIdResp{}, nil
}
