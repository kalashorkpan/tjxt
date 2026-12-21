// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"fmt"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type BaseInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBaseInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BaseInfoLogic {
	return &BaseInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// BaseInfo 获取课程基础信息，对齐 Java CourseDraftServiceImpl.getCourseBaseInfo（see=true）。
// P0 简化：跳过跨服务的报名/学习/退款人数统计（trade/learning 服务），核心字段齐全。
func (l *BaseInfoLogic) BaseInfo(id int64) (resp *types.CourseBaseInfoVO, err error) {
	// 1. 查询课程
	course, err := l.svcCtx.CourseModel.FindOne(l.ctx, id)
	if err != nil {
		return nil, errcode.New("课程信息不存在")
	}

	vo := &types.CourseBaseInfoVO{
		Id:            course.Id,
		Name:          course.Name,
		CoverUrl:      course.CoverUrl,
		Price:         course.Price,
		ValidDuration: course.ValidDuration,
		Score:         course.Score,
		CataTotalNum:  course.SectionNum.Int64,
		Free:          course.Free == 1,
		FirstCateId:   course.FirstCateId,
		SecondCateId:  course.SecondCateId,
		ThirdCateId:   course.ThirdCateId,
		Status:        course.Status,
	}

	// 2. 查询课程内容（介绍/人群/详情）
	if content, err := l.svcCtx.CourseContentModel.FindOne(l.ctx, id); err == nil {
		vo.Introduce = content.CourseIntroduce
		vo.UsePeople = content.UsePeople
		vo.Detail = content.CourseDetail
	}

	// 3. 查询分类名拼接 cateNames（一级/二级/三级）
	cateNames := l.buildCateNames(course.FirstCateId, course.SecondCateId, course.ThirdCateId)
	vo.CateNames = cateNames

	return vo, nil
}

// buildCateNames 按分类 id 拼接分类名，形如 "一级/二级/三级"。
func (l *BaseInfoLogic) buildCateNames(first, second, third int64) string {
	ids := []int64{first, second, third}
	categories, err := l.svcCtx.CategoryModel.ListByIds(l.ctx, ids)
	if err != nil || len(categories) == 0 {
		return ""
	}
	nameMap := make(map[int64]string, len(categories))
	for _, c := range categories {
		nameMap[c.Id] = c.Name
	}
	return fmt.Sprintf("%s/%s/%s", nameMap[first], nameMap[second], nameMap[third])
}
