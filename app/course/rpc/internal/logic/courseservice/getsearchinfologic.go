package courseservicelogic

import (
	"context"

	"tianji/app/course/model"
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

// 查询课程搜索信息（对齐 Java CourseInfoController.getSearchInfo）。
func (l *GetSearchInfoLogic) GetSearchInfo(in *course.GetSearchInfoReq) (*course.GetSearchInfoResp, error) {
	c, err := l.svcCtx.CourseModel.FindOne(l.ctx, in.GetId())
	if err != nil {
		if err == model.ErrNotFound {
			return &course.GetSearchInfoResp{}, nil
		}
		return nil, err
	}
	return &course.GetSearchInfoResp{Id: c.Id, Name: c.Name}, nil
}
