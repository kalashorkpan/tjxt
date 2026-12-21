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

type CatasLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCatasLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CatasLogic {
	return &CatasLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Catas 获取课程目录（章节树），对齐 Java CourseCatalogueDraftService.queryCourseCatalogues。
// 结构：章(type=1) → 节(type=2)/测试(type=3)。
func (l *CatasLogic) Catas(id int64) (resp []types.CataVO, err error) {
	catalogues, err := l.svcCtx.CourseCatalogueModel.ListByCourseId(l.ctx, id)
	if err != nil || len(catalogues) == 0 {
		return []types.CataVO{}, nil
	}

	return buildCataTree(catalogues), nil
}

// buildCataTree 将扁平目录列表组装成树（章→节/测试）。
func buildCataTree(catalogues []*model.CourseCatalogue) []types.CataVO {
	// 按章分组：parent_catalogue_id=0 的是章，其余是节/测试
	chapterMap := make(map[int64]*types.CataVO)
	var chapters []types.CataVO

	for _, c := range catalogues {
		if c.Type == 1 { // 章
			chapterMap[c.Id] = &types.CataVO{
				Id:            c.Id,
				Index:         c.CIndex,
				Name:          c.Name,
				MediaDuration: c.MediaDuration,
				Type:          c.Type,
				Sections:      []types.CataVO{},
			}
		}
	}

	// 组装节的顺序
	var order []*model.CourseCatalogue
	for _, c := range catalogues {
		if c.Type == 1 {
			order = append(order, c)
		}
	}

	for _, c := range catalogues {
		if c.Type != 1 { // 节或测试
			section := types.CataVO{
				Id:            c.Id,
				Index:         c.CIndex,
				Name:          c.Name,
				MediaDuration: c.MediaDuration,
				Trailer:       c.Trailer == 1,
				MediaId:       c.MediaId,
				MediaName:     c.VideoName,
				Type:          c.Type,
				Sections:      []types.CataVO{},
			}
			if chapter, ok := chapterMap[c.ParentCatalogueId]; ok {
				chapter.Sections = append(chapter.Sections, section)
			}
		}
	}

	// 按 c_index 顺序输出章
	for _, c := range order {
		if chapter, ok := chapterMap[c.Id]; ok {
			chapters = append(chapters, *chapter)
		}
	}

	return chapters
}
