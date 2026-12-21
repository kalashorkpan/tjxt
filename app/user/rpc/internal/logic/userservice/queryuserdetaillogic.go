package userservicelogic

import (
	"context"
	"errors"

	"tianji/app/user/model"
	"tianji/app/user/rpc/internal/svc"
	"tianji/app/user/rpc/user"
	"tianji/pkg/crypto"

	"github.com/zeromicro/go-zero/core/logx"
)

const (
	// 用户类型（对齐 Java UserType）
	userTypeStaff   = 1 // 员工
	userTypeStudent = 2 // 学生
	userTypeTeacher = 3 // 老师

	// 角色 id（对齐 Java UserConstants）
	studentRoleID = 2
	teacherRoleID = 3

	// 登录方式（对齐 LoginFormDTO.type）
	loginByPw         = 1 // 密码登录
	loginByVerifyCode = 2 // 验证码登录
)

type QueryUserDetailLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryUserDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserDetailLogic {
	return &QueryUserDetailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// QueryUserDetail 登录校验，返回用户详情。
// 对齐 Java UserServiceImpl.queryUserDetail：查用户（用户名或手机号）→ 校验禁用 → 校验密码 →
// 判断用户类型与登录端是否匹配 → 计算 roleId。
func (l *QueryUserDetailLogic) QueryUserDetail(in *user.QueryUserDetailReq) (*user.QueryUserDetailResp, error) {
	// 1. 查询并校验用户
	u, err := l.authenticate(in)
	if err != nil {
		return nil, err
	}

	// 2. 判断用户类型与登录端是否匹配（对齐 isStaff ^ user.type != STUDENT）
	if in.IsStaff == (u.Type == userTypeStudent) {
		if in.IsStaff {
			return nil, errors.New("非管理端用户")
		}
		return nil, errors.New("非学生端用户")
	}

	// 3. 计算 roleId
	roleId := l.handleRoleId(u)

	return &user.QueryUserDetailResp{
		UserId:   u.Id,
		Username: u.Username,
		Type:     int32(u.Type),
		RoleId:   roleId,
	}, nil
}

// authenticate 根据登录方式校验用户，返回用户实体。
func (l *QueryUserDetailLogic) authenticate(in *user.QueryUserDetailReq) (*model.User, error) {
	switch in.LoginType {
	case loginByVerifyCode:
		// 验证码登录：仅按手机号查询（验证码校验在 auth 或 message 服务完成）
		if in.CellPhone == "" {
			return nil, errors.New("手机号不能为空")
		}
		u, err := l.svcCtx.UserModel.FindOneByCellPhone(l.ctx, in.CellPhone)
		if err != nil {
			return nil, errors.New("手机号不存在")
		}
		if u.Status == 0 {
			return nil, errors.New("账号已冻结")
		}
		return u, nil
	default:
		// 密码登录（type=1）
		return l.loginByPassword(in)
	}
}

// loginByPassword 用户名或手机号 + 密码登录，对齐 Java loginByPw。
func (l *QueryUserDetailLogic) loginByPassword(in *user.QueryUserDetailReq) (*model.User, error) {
	if in.Username == "" && in.CellPhone == "" {
		return nil, errors.New("用户名或手机号不能为空")
	}

	// 优先按用户名查，否则按手机号查
	var (
		u   *model.User
		err error
	)
	if in.Username != "" {
		u, err = l.svcCtx.UserModel.FindOneByUsername(l.ctx, in.Username)
		if err != nil && in.CellPhone != "" {
			u, err = l.svcCtx.UserModel.FindOneByCellPhone(l.ctx, in.CellPhone)
		}
	} else {
		u, err = l.svcCtx.UserModel.FindOneByCellPhone(l.ctx, in.CellPhone)
	}
	if err != nil {
		return nil, errors.New("用户登录信息错误")
	}

	// 校验禁用
	if u.Status == 0 {
		return nil, errors.New("账号已冻结")
	}

	// 校验密码
	if !crypto.CheckPassword(in.Password, u.Password) {
		return nil, errors.New("用户登录信息错误")
	}

	return u, nil
}

// handleRoleId 对齐 Java handleRoleId：学生=2，老师=3，员工=查 user_detail 的 roleId。
func (l *QueryUserDetailLogic) handleRoleId(u *model.User) int64 {
	switch u.Type {
	case userTypeStudent:
		return studentRoleID
	case userTypeTeacher:
		return teacherRoleID
	case userTypeStaff:
		detail, err := l.svcCtx.UserDetail.FindOne(l.ctx, u.Id)
		if err != nil {
			return 0
		}
		return detail.RoleId
	default:
		return 0
	}
}
