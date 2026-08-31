package domain

type RoleWithPermissions struct {
	Slug        string       `json:"slug"`
	Name        string       `json:"name"`
	Permissions []Permission `json:"permissions"`
}

type UpdateRolePermissionsInput struct {
	PermissionKeys []string `json:"permission_keys"` // e.g. ["products:read","products:create"]
}
