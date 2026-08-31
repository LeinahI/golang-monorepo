package domain

type RoleWithPermissions struct {
	Slug        string       `json:"slug"`
	Name        string       `json:"name"`
	UserCount   int          `json:"user_count"`
	Permissions []Permission `json:"permissions"`
}

type CreateRoleInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type UpdateRoleInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type UpdateRolePermissionsInput struct {
	PermissionKeys []string `json:"permission_keys"` // e.g. ["products:read","products:create"]
}
