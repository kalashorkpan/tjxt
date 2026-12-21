package logic

import (
	"tianji/app/course/api/internal/types"
	"tianji/app/course/model"
	"tianji/pkg/errcode"
)

// pages 计算总页数。
func pages(total, pageSize int64) int64 {
	if pageSize <= 0 {
		return 0
	}
	return (total + pageSize - 1) / pageSize
}

// categoryToVO 将 Category 转为 CategoryVO。
func categoryToVO(c *model.Category) types.CategoryVO {
	return types.CategoryVO{
		Id:       c.Id,
		Name:     c.Name,
		Level:    int(c.Level),
		ParentId: c.ParentId,
	}
}

// categoryToVOs 批量转换。
func categoryToVOs(list []*model.Category) []types.CategoryVO {
	resp := make([]types.CategoryVO, 0, len(list))
	for _, c := range list {
		resp = append(resp, categoryToVO(c))
	}
	return resp
}

// courseToPageVO 将 Course 转为分页 VO。
func courseToPageVO(c *model.Course) types.CoursePageVO {
	return types.CoursePageVO{
		Id:       c.Id,
		Name:     c.Name,
		Price:    float64(c.Price) / 100, // 分转元
		Category: c.FirstCateId,
	}
}

// cataSimpleToVO 将目录转为简单信息 VO。
func cataSimpleToVO(c *model.CourseCatalogue) types.CataSimpleInfoVO {
	return types.CataSimpleInfoVO{Id: c.Id, Name: c.Name}
}

// notFoundErr 返回统一的「记录不存在」错误。
func notFoundErr(msg string) error {
	return errcode.New(msg)
}
