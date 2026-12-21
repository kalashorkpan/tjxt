package logic

import (
	"tianji/app/auth/api/internal/types"
	"tianji/app/auth/model"
	"tianji/pkg/errcode"
)

// pages 计算总页数。
func pages(total, pageSize int64) int64 {
	if pageSize <= 0 {
		return 0
	}
	return (total + pageSize - 1) / pageSize
}

// menuToVO 将 Menu 模型转为菜单选项 VO。
func menuToVO(m *model.Menu) types.MenuOptionVO {
	return types.MenuOptionVO{
		Id:       m.Id,
		Name:     m.Label,
		ParentId: m.ParentId,
	}
}

// menuToVOs 批量转换菜单。
func menuToVOs(list []*model.Menu) []types.MenuOptionVO {
	resp := make([]types.MenuOptionVO, 0, len(list))
	for _, m := range list {
		resp = append(resp, menuToVO(m))
	}
	return resp
}

// privilegeToVO 将 Privilege 模型转为权限选项 VO。
func privilegeToVO(p *model.Privilege) types.PrivilegeOptionVO {
	return types.PrivilegeOptionVO{
		Id:     p.Id,
		Name:   p.Intro,
		MenuId: p.MenuId.Int64,
	}
}

// privilegeToVOs 批量转换权限选项。
func privilegeToVOs(list []*model.Privilege) []types.PrivilegeOptionVO {
	resp := make([]types.PrivilegeOptionVO, 0, len(list))
	for _, p := range list {
		resp = append(resp, privilegeToVO(p))
	}
	return resp
}

// privilegeToDTO 将 Privilege 模型转为权限 DTO。
func privilegeToDTO(p *model.Privilege) types.PrivilegeDTO {
	return types.PrivilegeDTO{
		Id:     p.Id,
		Name:   p.Intro,
		MenuId: p.MenuId.Int64,
	}
}

// roleToDTO 将 Role 模型转为角色 DTO。
func roleToDTO(r *model.Role) types.RoleDTO {
	return types.RoleDTO{
		Id:   r.Id,
		Name: r.Name,
		Code: r.Code,
	}
}

// roleToDTOs 批量转换角色。
func roleToDTOs(list []*model.Role) []types.RoleDTO {
	resp := make([]types.RoleDTO, 0, len(list))
	for _, r := range list {
		resp = append(resp, roleToDTO(r))
	}
	return resp
}

// notFoundErr 返回统一的「记录不存在」错误。
func notFoundErr() error {
	return errcode.New("记录不存在")
}
