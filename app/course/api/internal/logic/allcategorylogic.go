// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/app/course/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type AllCategoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAllCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AllCategoryLogic {
	return &AllCategoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// AllCategory 获取所有课程分类（树形），对齐 Java CategoryServiceImpl.all。
// 流程：非 admin 查有课程的分类 id → 查未禁用分类 → 组树 → 过滤无三级子分类的。
func (l *AllCategoryLogic) AllCategory(req *types.CategoryAllQuery) (resp []types.SimpleCategoryVO, err error) {
	var categories []*model.Category

	if req.Admin {
		// 管理端：查全部启用分类
		categories, err = l.svcCtx.CategoryModel.ListAllByStatus(l.ctx, 1)
		if err != nil {
			return nil, err
		}
	} else {
		// 用户端：只查有课程的分类
		ids, err := l.svcCtx.CourseModel.FindCategoryIdListWithCourse(l.ctx)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return []types.SimpleCategoryVO{}, nil
		}
		categories, err = l.svcCtx.CategoryModel.ListByIds(l.ctx, ids)
		if err != nil {
			return nil, err
		}
		// 过滤未启用的
		enabled := make([]*model.Category, 0, len(categories))
		for _, c := range categories {
			if c.Status == 1 {
				enabled = append(enabled, c)
			}
		}
		categories = enabled
	}

	// 组树
	tree := buildCategoryTree(categories)
	// 过滤掉没有三级子分类的分类
	return filterCategoryTree(tree), nil
}

// buildCategoryTree 将扁平分类列表组装成树（按 parent_id）。
func buildCategoryTree(categories []*model.Category) []types.SimpleCategoryVO {
	nodeMap := make(map[int64]*types.SimpleCategoryVO)
	for _, c := range categories {
		nodeMap[c.Id] = &types.SimpleCategoryVO{
			Id:       c.Id,
			Name:     c.Name,
			Level:    int(c.Level),
			ParentId: c.ParentId,
			Children: []types.SimpleCategoryVO{},
		}
	}

	var roots []types.SimpleCategoryVO
	for _, c := range categories {
		node := nodeMap[c.Id]
		if c.ParentId == 0 {
			roots = append(roots, *node)
		} else if parent, ok := nodeMap[c.ParentId]; ok {
			parent.Children = append(parent.Children, *node)
		}
	}
	return roots
}

// filterCategoryTree 过滤掉没有三级子分类的顶层分类（对齐 Java filter）。
func filterCategoryTree(tree []types.SimpleCategoryVO) []types.SimpleCategoryVO {
	result := make([]types.SimpleCategoryVO, 0, len(tree))
	for _, node := range tree {
		// 递归过滤子节点
		node.Children = filterCategoryTree(node.Children)
		// 保留条件：有子节点，或自身是三级（level=3）
		if len(node.Children) > 0 || node.Level == 3 {
			result = append(result, node)
		}
	}
	return result
}
