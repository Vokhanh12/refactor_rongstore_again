package application

import "uuid"

type CreateRoleCommand struct {
	ScopeID         *uuid.UUID
	RoleScopeType   string
	Code            string
	Name            string
	Description     *string
	RoleAccessScope string
	Level           int32
	IsSystem        bool
	IsActive        bool
	IsSuper         bool
}

type CreateRoleCommandResult struct {
	Role *Role
}

type UpdateRoleCommand struct {
	ID              uuid.UUID
	ScopeID         *uuid.UUID
	RoleScopeType   string
	Code            string
	Name            string
	Description     *string
	RoleAccessScope string
	Level           int32
	IsSystem        bool
	IsActive        bool
	IsSuper         bool
}

type UpdateRoleCommandResult struct {
	Role Role
}

type DeleteRoleCommand struct {
	ID uuid.UUID
}
type DeleteRoleCommandResult struct{}
