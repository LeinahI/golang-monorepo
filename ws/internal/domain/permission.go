package domain

import "fmt"

type Resource string

const (
	ResourceCategories   Resource = "categories"
	ResourceProducts     Resource = "products"
	ResourceUsers        Resource = "users"
	ResourcePayments     Resource = "payments"
	ResourceUserPrestige Resource = "user_prestige"
	ResourceRoles        Resource = "roles"
)

type Action string

const (
	ActionCreate Action = "create"
	ActionRead   Action = "read"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
)

type Permission struct {
	Resource Resource `json:"resource"`
	Action   Action   `json:"action"`
}

func (p Permission) Key() string {
	return fmt.Sprintf("%s:%s", p.Resource, p.Action)
}

func ParsePermission(key string) (Permission, error) {
	// split "products:delete"
	for i := 0; i < len(key); i++ {
		if key[i] == ':' {
			return Permission{
				Resource: Resource(key[:i]),
				Action:   Action(key[i+1:]),
			}, nil
		}
	}
	return Permission{}, fmt.Errorf("%w: invalid permission key %q", ErrInvalid, key)
}

func HasPermission(permissions []Permission, resource Resource, action Action) bool {
	for _, p := range permissions {
		if p.Resource == resource && p.Action == action {
			return true
		}
	}
	return false
}

// StaffReadResources — any read on these grants admin-panel access.
var StaffReadResources = []Resource{
	ResourceCategories,
	ResourceProducts,
	ResourceUsers,
	ResourcePayments,
	ResourceUserPrestige,
	ResourceRoles,
}

func HasStaffAccess(permissions []Permission) bool {
	for _, resource := range StaffReadResources {
		if HasPermission(permissions, resource, ActionRead) {
			return true
		}
	}
	return false
}
