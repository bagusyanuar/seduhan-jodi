package domain

import "context"

// Permission represents a catalog entry in org.permissions.
type Permission struct {
	Code           string
	Module         string
	GroupLabel     string
	Label          string
	Description    *string
	SortOrder      int
	OwnerOnlyGrant bool
}

// PermissionRepository reads the system permission catalog.
type PermissionRepository interface {
	ListAll(ctx context.Context) ([]Permission, error)
	ListByCodes(ctx context.Context, codes []string) ([]Permission, error)
	CountAll(ctx context.Context) (int, error)
}
