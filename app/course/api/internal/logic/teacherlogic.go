// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/app/user/rpc/userservice"

	"github.com/zeromicro/go-zero/core/logx"
)

type TeacherLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTeacherLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TeacherLogic {
	return &TeacherLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Teacher 查询课程讲师信息，对齐 Java CourseTeacherServiceImpl.queryTeachers。
// 流程：查课程讲师关系 → 调 user 服务查讲师详情 → 组装。
func (l *TeacherLogic) Teacher(id int64) (resp []types.CourseTeacherVO, err error) {
	// 1. 查询课程讲师关系
	teachers, err := l.svcCtx.CourseTeacherModel.ListByCourseId(l.ctx, id)
	if err != nil || len(teachers) == 0 {
		return []types.CourseTeacherVO{}, nil
	}

	// 2. 提取讲师 id，调 user 服务查详情
	teacherIds := make([]int64, 0, len(teachers))
	for _, t := range teachers {
		teacherIds = append(teacherIds, t.TeacherId)
	}
	userResp, err := l.svcCtx.UserRpc.QueryUserByIds(l.ctx, &userservice.QueryUserByIdsReq{Ids: teacherIds})
	if err != nil {
		return []types.CourseTeacherVO{}, nil
	}
	detailMap := make(map[int64]*userservice.UserDTO, len(userResp.Users))
	for _, u := range userResp.Users {
		detailMap[u.Id] = u
	}

	// 3. 组装
	result := make([]types.CourseTeacherVO, 0, len(teachers))
	for _, t := range teachers {
		vo := types.CourseTeacherVO{
			Id:     t.Id,
			IsShow: t.IsShow == 1,
		}
		if d, ok := detailMap[t.TeacherId]; ok {
			vo.Icon = d.Icon
			vo.Photo = d.Photo
			vo.Name = d.Name
			vo.Introduce = d.Intro
			vo.Job = d.Job
		}
		result = append(result, vo)
	}

	return result, nil
}
