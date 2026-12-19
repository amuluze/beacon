// Package service
// Date       : 2024/9/4 14:56
// Author     : Amu
// Description:
package service

import (
	"beacon/pkg/auth"
	"beacon/pkg/errors"
	"beacon/service/account/repository"
	"beacon/service/model"
	"beacon/service/schema"
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/casbin/casbin/v2"
	"github.com/google/wire"
	"gorm.io/gorm"
)

var AccountServiceSet = wire.NewSet(NewAccountService, wire.Bind(new(IAccountService), new(*AccountService)))

var _ IAccountService = (*AccountService)(nil)

type IAccountService interface {
	UserQuery(context.Context, schema.UserQueryArgs) (schema.UserQueryReply, error)
	UserCreate(context.Context, schema.UserCreateArgs) error
	UserUpdate(context.Context, schema.UserUpdateArgs) error
	UserDelete(context.Context, schema.UserDeleteArgs) error

	RoleQuery(context.Context, schema.RoleQueryArgs) (schema.RoleQueryReply, error)
	RoleCreate(context.Context, schema.RoleCreateArgs) error
	RoleUpdate(context.Context, schema.RoleUpdateArgs) error
	RoleDelete(context.Context, schema.RoleDeleteArgs) error

	ResourceQuery(context.Context, schema.ResourceQueryArgs) (schema.ResourceQueryReply, error)
	ResourceStatusUpdate(context.Context, schema.ResourceStatusUpdateArgs) error
}

// 资源管理自身与查询会话所需的接口不能被禁用，否则管理员无法再进入接口管理恢复权限。
var protectedResourcePermissionPrefixes = []string{"/api/v1/resource/"}
var protectedResourcePermissionPaths = map[string]struct{}{
	"/api/v1/auth/user_info": {},
}

type AccountService struct {
	Enforcer          *casbin.SyncedEnforcer
	AccountRepository repository.IAccountRepository
}

func NewAccountService(accountRepository repository.IAccountRepository, enforcer *casbin.SyncedEnforcer) *AccountService {
	return &AccountService{AccountRepository: accountRepository, Enforcer: enforcer}
}

func (a *AccountService) UserQuery(ctx context.Context, args schema.UserQueryArgs) (schema.UserQueryReply, error) {
	result := schema.UserQueryReply{Total: 0, Data: make([]schema.User, 0)}
	count, err := a.AccountRepository.UserCount(ctx)
	if err != nil {
		return result, err
	}
	result.Total = int(count)
	users, err := a.AccountRepository.UserQuery(ctx, args)
	if err != nil {
		return result, err
	}
	for _, u := range users {
		schemaRoles := make([]schema.Role, 0)
		for _, r := range u.Roles {
			schemaRoles = append(schemaRoles, schema.Role{
				ID:     r.ID.String(),
				Name:   r.Name,
				Status: r.Status,
				Remark: r.Remark,
			})
		}
		result.Data = append(result.Data, schema.User{
			ID:        u.ID.String(),
			Username:  u.Username,
			Remark:    u.Remark,
			Status:    u.Status,
			Roles:     schemaRoles,
			IsAdmin:   u.IsAdmin,
			CreatedAt: u.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return result, nil
}

func (a *AccountService) UserCreate(ctx context.Context, args schema.UserCreateArgs) error {
	if err := auth.ValidatePassword(args.Password); err != nil {
		return errors.New400Error(err.Error())
	}
	user, err := a.AccountRepository.UserCreate(ctx, args)
	if err != nil {
		return err
	}
	for _, role := range user.Roles {
		_, err := a.Enforcer.AddNamedGroupingPolicy("g", user.ID.String(), role.ID.String())
		if err != nil {
			return err
		}
	}
	return nil
}

func (a *AccountService) UserUpdate(ctx context.Context, args schema.UserUpdateArgs) error {
	user, err := a.AccountRepository.UserUpdate(ctx, args)
	if err != nil {
		slog.Error("Error updating user", "error", err)
		return err
	}
	slog.Info("user updated", "user_id", user.ID.String(), "username", user.Username)
	for _, roleID := range args.RoleIDs {
		_, err := a.Enforcer.RemoveNamedGroupingPolicy("g", user.ID.String(), roleID)
		if err != nil {
			return err
		}
	}
	for _, role := range user.Roles {
		_, err := a.Enforcer.AddNamedGroupingPolicy("g", user.ID.String(), role.ID.String())
		if err != nil {
			return err
		}
	}
	return nil
}

func (a *AccountService) UserDelete(ctx context.Context, args schema.UserDeleteArgs) error {
	queryArgs := schema.UserQueryArgs{
		IDs: args.IDs,
	}
	users, err := a.AccountRepository.UserQuery(ctx, queryArgs)
	if err != nil {
		return err
	}
	if len(users) != len(args.IDs) {
		return gorm.ErrRecordNotFound
	}

	err = a.AccountRepository.UserDelete(ctx, args)
	if err != nil {
		return err
	}

	for _, user := range users {
		for _, role := range user.Roles {
			_, err := a.Enforcer.RemoveNamedGroupingPolicy("g", user.ID.String(), role.ID.String())
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *AccountService) RoleQuery(ctx context.Context, args schema.RoleQueryArgs) (schema.RoleQueryReply, error) {
	result := schema.RoleQueryReply{Total: 0, Data: make([]schema.Role, 0)}
	count, err := a.AccountRepository.RoleCount(ctx)
	if err != nil {
		return result, err
	}
	result.Total = int(count)
	roles, err := a.AccountRepository.RoleQuery(ctx, args)
	if err != nil {
		return result, err
	}
	for _, role := range roles {
		schemaResources := make([]schema.Resource, 0)
		for _, resource := range role.Resources {
			if resource.Name == "" {
				continue
			}
			schemaResources = append(schemaResources, schema.Resource{
				ID:     resource.ID.String(),
				Name:   resource.Name,
				Status: resource.Status,
				Path:   resource.Path,
				Method: resource.Method,
			})
		}
		result.Data = append(result.Data, schema.Role{
			ID:        role.ID.String(),
			Name:      role.Name,
			Status:    role.Status,
			Remark:    role.Remark,
			CreatedAt: role.CreatedAt.Format("2006-01-02 15:04:05"),
			Resources: schemaResources,
		})
	}
	return result, nil
}

func (a *AccountService) RoleCreate(ctx context.Context, args schema.RoleCreateArgs) error {
	role, err := a.AccountRepository.RoleCreate(ctx, args)
	if err != nil {
		return err
	}
	for _, resource := range role.Resources {
		if resource.Status != 1 {
			continue
		}
		_, err := a.Enforcer.AddNamedPolicy("p", role.ID.String(), resource.Path, resource.Method)
		if err != nil {
			return err
		}
	}
	return nil
}

func (a *AccountService) RoleUpdate(ctx context.Context, args schema.RoleUpdateArgs) error {
	role, err := a.AccountRepository.RoleUpdate(ctx, args)
	if err != nil {
		return err
	}
	for _, resourceID := range args.ResourceIDs {
		resources, err := a.AccountRepository.ResourceQuery(ctx, schema.ResourceQueryArgs{ID: resourceID})
		if err != nil {
			return err
		}
		if len(resources) == 0 {
			return fmt.Errorf("resource %s not found", resourceID)
		}
		_, err = a.Enforcer.RemoveNamedPolicy("p", role.ID.String(), resources[0].Path, resources[0].Method)
		if err != nil {
			return err
		}
	}
	for _, resource := range role.Resources {
		if resource.Status != 1 {
			continue
		}
		_, err := a.Enforcer.AddNamedPolicy("p", role.ID.String(), resource.Path, resource.Method)
		if err != nil {
			return err
		}
	}
	return nil
}

func (a *AccountService) RoleDelete(ctx context.Context, args schema.RoleDeleteArgs) error {
	queryArgs := schema.RoleQueryArgs{
		IDs: args.IDs,
	}
	roles, err := a.AccountRepository.RoleQuery(ctx, queryArgs)
	if err != nil {
		return err
	}
	err = a.AccountRepository.RoleDelete(ctx, args)
	if err != nil {
		return err
	}
	for _, role := range roles {
		for _, resource := range role.Resources {
			_, err := a.Enforcer.RemoveNamedPolicy("p", role.ID.String(), resource.Path, resource.Method)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *AccountService) ResourceStatusUpdate(ctx context.Context, args schema.ResourceStatusUpdateArgs) error {
	resources, err := a.AccountRepository.ResourceQuery(ctx, schema.ResourceQueryArgs{ID: args.ID})
	if err != nil {
		return err
	}
	if len(resources) == 0 {
		return gorm.ErrRecordNotFound
	}
	resource := resources[0]
	if resource.Status == args.Status {
		return nil
	}
	if args.Status == 2 && isProtectedResourcePermission(resource.Path) {
		return errors.New400Error("资源管理接口不可禁用")
	}
	roles, err := a.AccountRepository.RoleQuery(ctx, schema.RoleQueryArgs{})
	if err != nil {
		return err
	}
	if err := a.AccountRepository.ResourceStatusUpdate(ctx, args); err != nil {
		return err
	}
	if err := a.syncResourcePolicies(roles, resource, args.Status); err != nil {
		if rollbackErr := a.AccountRepository.ResourceStatusUpdate(ctx, schema.ResourceStatusUpdateArgs{
			ID:     args.ID,
			Status: resource.Status,
		}); rollbackErr != nil {
			slog.Error("rollback resource status failed", "resource_id", args.ID, "error", rollbackErr)
		}
		return err
	}
	return nil
}

func isProtectedResourcePermission(path string) bool {
	if _, ok := protectedResourcePermissionPaths[path]; ok {
		return true
	}
	for _, prefix := range protectedResourcePermissionPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// 资源启停后只同步该资源的路径与方法策略：禁用移除全部角色策略，启用按现有角色关联恢复。
func (a *AccountService) syncResourcePolicies(roles model.Roles, resource *model.Resource, status int) error {
	for _, role := range roles {
		linked := false
		for _, assigned := range role.Resources {
			if assigned.ID == resource.ID {
				linked = true
				break
			}
		}
		if !linked {
			continue
		}
		if status == 2 {
			if _, err := a.Enforcer.RemoveNamedPolicy("p", role.ID.String(), resource.Path, resource.Method); err != nil {
				return err
			}
			continue
		}
		if _, err := a.Enforcer.AddNamedPolicy("p", role.ID.String(), resource.Path, resource.Method); err != nil {
			return err
		}
	}
	return nil
}

func (a *AccountService) ResourceQuery(ctx context.Context, args schema.ResourceQueryArgs) (schema.ResourceQueryReply, error) {
	result := schema.ResourceQueryReply{Data: make([]schema.Resource, 0), Total: 0}
	count, err := a.AccountRepository.ResourceCount(ctx)
	if err != nil {
		return result, err
	}
	result.Total = int(count)
	resources, err := a.AccountRepository.ResourceQuery(ctx, args)
	if err != nil {
		return result, err
	}
	for _, resource := range resources {
		if resource.Name == "" {
			continue
		}

		result.Data = append(result.Data, schema.Resource{
			ID:     resource.ID.String(),
			Name:   resource.Name,
			Status: resource.Status,
			Path:   resource.Path,
			Method: resource.Method,
		})
	}
	return result, nil
}
