package courseservicelogic

import (
	"context"

	"tianji/app/course/rpc/course"
	"tianji/app/course/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetSimpleInfoListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetSimpleInfoListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSimpleInfoListLogic {
	return &GetSimpleInfoListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询课程简单信息列表
func (l *GetSimpleInfoListLogic) GetSimpleInfoList(in *course.GetSimpleInfoListReq) (*course.GetSimpleInfoListResp, error) {
	list, err := l.svcCtx.CourseModel.FindByIds(l.ctx, in.GetIds())
	if err != nil {
		return nil, err
	}

	resp := &course.GetSimpleInfoListResp{
		List: make([]*course.CourseSimpleInfo, 0, len(list)),
	}
	for _, c := range list {
		info := &course.CourseSimpleInfo{
			Id:              c.Id,
			Name:            c.Name,
			CoverUrl:        c.CoverUrl,
			ValidDuration:   c.ValidDuration,
			Price:           c.Price,
			Free:            c.Free,
			Status:          c.Status,
			ThirdCateId:     c.ThirdCateId,
			PurchaseEndTime: c.PurchaseEndTime.Unix(),
		}
		if c.SectionNum.Valid {
			info.SectionNum = c.SectionNum.Int64
		}
		resp.List = append(resp.List, info)
	}
	return resp, nil
}
