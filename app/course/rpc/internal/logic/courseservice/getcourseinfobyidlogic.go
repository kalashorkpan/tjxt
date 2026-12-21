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
	c, err := l.svcCtx.CourseModel.FindOne(l.ctx, in.GetId())
	if err != nil {
		return nil, err
	}

	resp := &course.GetCourseInfoByIdResp{
		Id:            c.Id,
		Name:          c.Name,
		CoverUrl:      c.CoverUrl,
		ValidDuration: c.ValidDuration,
	}
	if c.SectionNum.Valid {
		resp.SectionNum = c.SectionNum.Int64
	}
	return resp, nil
}
