package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

type builtinRoleModel struct {
	Code        string  `gorm:"column:code;primaryKey"`
	Name        string  `gorm:"column:name"`
	Description *string `gorm:"column:description"`
	SortOrder   int     `gorm:"column:sort_order"`
}

func (builtinRoleModel) TableName() string { return "org.builtin_roles" }

type builtinRolePermissionModel struct {
	RoleCode       string `gorm:"column:role_code;primaryKey"`
	PermissionCode string `gorm:"column:permission_code;primaryKey"`
}

func (builtinRolePermissionModel) TableName() string { return "org.builtin_role_permissions" }

type roleModel struct {
	ID          string    `gorm:"column:id;primaryKey"`
	CompanyID   string    `gorm:"column:company_id"`
	Code        *string   `gorm:"column:code"`
	Name        string    `gorm:"column:name"`
	Description *string   `gorm:"column:description"`
	IsSystem    bool      `gorm:"column:is_system"`
	Status      string    `gorm:"column:status"`
	Version     int       `gorm:"column:version"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
	CreatedBy   *string   `gorm:"column:created_by"`
	UpdatedBy   *string   `gorm:"column:updated_by"`
}

func (roleModel) TableName() string { return "org.roles" }

func (m roleModel) toDomain() domain.Role {
	return domain.Role{
		ID:          m.ID,
		CompanyID:   m.CompanyID,
		Code:        m.Code,
		Name:        m.Name,
		Description: m.Description,
		IsSystem:    m.IsSystem,
		Status:      m.Status,
		Version:     m.Version,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		CreatedBy:   m.CreatedBy,
		UpdatedBy:   m.UpdatedBy,
	}
}

func roleModelFromDomain(r domain.Role) roleModel {
	return roleModel{
		ID:          r.ID,
		CompanyID:   r.CompanyID,
		Code:        r.Code,
		Name:        r.Name,
		Description: r.Description,
		IsSystem:    r.IsSystem,
		Status:      r.Status,
		Version:     r.Version,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
		CreatedBy:   r.CreatedBy,
		UpdatedBy:   r.UpdatedBy,
	}
}

type rolePermissionModel struct {
	RoleID         string `gorm:"column:role_id;primaryKey"`
	PermissionCode string `gorm:"column:permission_code;primaryKey"`
}

func (rolePermissionModel) TableName() string { return "org.role_permissions" }

type userRoleModel struct {
	ID        string    `gorm:"column:id;primaryKey"`
	CompanyID string    `gorm:"column:company_id"`
	UserID    string    `gorm:"column:user_id"`
	RoleID    string    `gorm:"column:role_id"`
	OutletID  *string   `gorm:"column:outlet_id"`
	CreatedAt time.Time `gorm:"column:created_at"`
	CreatedBy *string   `gorm:"column:created_by"`
}

func (userRoleModel) TableName() string { return "org.user_roles" }

type roleRepository struct {
	db *gorm.DB
}

// NewRoleRepository creates a GORM-backed domain.RoleRepository.
func NewRoleRepository(db *gorm.DB) domain.RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) GetByID(ctx context.Context, companyID, id string) (domain.Role, error) {
	var m roleModel
	err := dbWithContext(ctx, r.db).Where("company_id = ? AND id = ?", companyID, id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Role{}, domain.ErrRoleNotFound
	}
	if err != nil {
		return domain.Role{}, err
	}
	return m.toDomain(), nil
}

func (r *roleRepository) GetByIDForUpdate(ctx context.Context, companyID, id string) (domain.Role, error) {
	var m roleModel
	err := dbWithContext(ctx, r.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("company_id = ? AND id = ?", companyID, id).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Role{}, domain.ErrRoleNotFound
	}
	if err != nil {
		return domain.Role{}, err
	}
	return m.toDomain(), nil
}

func (r *roleRepository) GetByIDsForShare(ctx context.Context, companyID string, ids []string) ([]domain.Role, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []roleModel
	if err := dbWithContext(ctx, r.db).
		Clauses(clause.Locking{Strength: "SHARE"}).
		Where("company_id = ? AND id IN ?", companyID, ids).
		Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Role, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, nil
}

func (r *roleRepository) GetByCode(ctx context.Context, companyID, code string) (domain.Role, error) {
	var m roleModel
	err := dbWithContext(ctx, r.db).Where("company_id = ? AND code = ?", companyID, code).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Role{}, domain.ErrRoleNotFound
	}
	if err != nil {
		return domain.Role{}, err
	}
	return m.toDomain(), nil
}

func (r *roleRepository) GetByCodeForUpdate(ctx context.Context, companyID, code string) (domain.Role, error) {
	var m roleModel
	err := dbWithContext(ctx, r.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("company_id = ? AND code = ?", companyID, code).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Role{}, domain.ErrRoleNotFound
	}
	if err != nil {
		return domain.Role{}, err
	}
	return m.toDomain(), nil
}

func (r *roleRepository) List(ctx context.Context, companyID string, filter domain.RoleFilter, params domain.ListParams) ([]domain.Role, int64, error) {
	q := dbWithContext(ctx, r.db).Model(&roleModel{}).Where("company_id = ?", companyID)
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Search != "" {
		like := "%" + escapeLike(domain.NormalizeIdentifier(filter.Search)) + "%"
		q = q.Where(`lower(name) LIKE ? ESCAPE '\'`, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []roleModel
	if err := q.Order("is_system DESC, name ASC").Offset(params.Offset()).Limit(params.PerPage).Find(&models).Error; err != nil {
		return nil, 0, err
	}
	out := make([]domain.Role, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, total, nil
}

func (r *roleRepository) Create(ctx context.Context, role domain.Role) error {
	m := roleModelFromDomain(role)
	if err := dbWithContext(ctx, r.db).Create(&m).Error; err != nil {
		return mapUniqueViolation(err)
	}
	return nil
}

func (r *roleRepository) Update(ctx context.Context, role domain.Role) error {
	res := dbWithContext(ctx, r.db).
		Model(&roleModel{}).
		Where("company_id = ? AND id = ? AND version = ?", role.CompanyID, role.ID, role.Version).
		Updates(map[string]any{
			"name":        role.Name,
			"description": role.Description,
			"status":      role.Status,
			"version":     gorm.Expr("version + 1"),
			"updated_at":  role.UpdatedAt,
			"updated_by":  role.UpdatedBy,
		})
	if res.Error != nil {
		return mapUniqueViolation(res.Error)
	}
	if res.RowsAffected == 0 {
		var count int64
		if err := dbWithContext(ctx, r.db).Model(&roleModel{}).Where("company_id = ? AND id = ?", role.CompanyID, role.ID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return domain.ErrRoleNotFound
		}
		return domain.ErrConflictStale
	}
	return nil
}

func (r *roleRepository) GetPermissions(ctx context.Context, roleID string) ([]string, error) {
	var codes []string
	err := dbWithContext(ctx, r.db).
		Model(&rolePermissionModel{}).
		Where("role_id = ?", roleID).
		Order("permission_code ASC").
		Pluck("permission_code", &codes).Error
	return codes, err
}

func (r *roleRepository) GetPermissionsByRoleIDs(ctx context.Context, roleIDs []string) ([]string, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}
	var codes []string
	err := dbWithContext(ctx, r.db).
		Model(&rolePermissionModel{}).
		Distinct("permission_code").
		Where("role_id IN ?", roleIDs).
		Order("permission_code ASC").
		Pluck("permission_code", &codes).Error
	return codes, err
}

func (r *roleRepository) CountPermissionsByRoleIDs(ctx context.Context, roleIDs []string) (map[string]int, error) {
	counts := make(map[string]int, len(roleIDs))
	if len(roleIDs) == 0 {
		return counts, nil
	}
	type row struct {
		RoleID string `gorm:"column:role_id"`
		Count  int    `gorm:"column:cnt"`
	}
	var rows []row
	err := dbWithContext(ctx, r.db).
		Model(&rolePermissionModel{}).
		Select("role_id, COUNT(*) AS cnt").
		Where("role_id IN ?", roleIDs).
		Group("role_id").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, rw := range rows {
		counts[rw.RoleID] = rw.Count
	}
	return counts, nil
}

func (r *roleRepository) ReplacePermissions(ctx context.Context, roleID string, codes []string) error {
	db := dbWithContext(ctx, r.db)
	if err := db.Where("role_id = ?", roleID).Delete(&rolePermissionModel{}).Error; err != nil {
		return err
	}
	if len(codes) == 0 {
		return nil
	}
	rows := make([]rolePermissionModel, 0, len(codes))
	for _, c := range codes {
		rows = append(rows, rolePermissionModel{RoleID: roleID, PermissionCode: c})
	}
	return db.Create(&rows).Error
}

func (r *roleRepository) ListBuiltinRoles(ctx context.Context) ([]domain.BuiltinRole, error) {
	var models []builtinRoleModel
	if err := dbWithContext(ctx, r.db).Order("sort_order ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.BuiltinRole, 0, len(models))
	for _, m := range models {
		out = append(out, domain.BuiltinRole{
			Code:        m.Code,
			Name:        m.Name,
			Description: m.Description,
			SortOrder:   m.SortOrder,
		})
	}
	return out, nil
}

func (r *roleRepository) GetBuiltinRolePermissions(ctx context.Context, roleCode string) ([]string, error) {
	var codes []string
	err := dbWithContext(ctx, r.db).
		Model(&builtinRolePermissionModel{}).
		Where("role_code = ?", roleCode).
		Order("permission_code ASC").
		Pluck("permission_code", &codes).Error
	return codes, err
}

type userRoleRepository struct {
	db *gorm.DB
}

// NewUserRoleRepository creates a GORM-backed domain.UserRoleRepository.
func NewUserRoleRepository(db *gorm.DB) domain.UserRoleRepository {
	return &userRoleRepository{db: db}
}

func (r *userRoleRepository) ListByUser(ctx context.Context, companyID, userID string) ([]domain.Role, error) {
	var models []roleModel
	err := dbWithContext(ctx, r.db).
		Table("org.roles AS r").
		Select("r.*").
		Joins("JOIN org.user_roles ur ON ur.role_id = r.id").
		Where("ur.company_id = ? AND ur.user_id = ?", companyID, userID).
		Order("r.name ASC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.Role, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, nil
}

func (r *userRoleRepository) ListActiveBySubject(ctx context.Context, companyID, userID, outletID string) ([]domain.Role, error) {
	q := dbWithContext(ctx, r.db).
		Table("org.roles AS r").
		Select("r.*").
		Joins("JOIN org.user_roles ur ON ur.role_id = r.id").
		Where("ur.company_id = ? AND ur.user_id = ? AND r.company_id = ? AND r.status = ?", companyID, userID, companyID, domain.RoleStatusActive)

	if outletID == "" {
		q = q.Where("ur.outlet_id IS NULL")
	} else {
		q = q.Where("(ur.outlet_id IS NULL OR ur.outlet_id = ?)", outletID)
	}

	var models []roleModel
	if err := q.Order("r.name ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Role, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, nil
}

func (r *userRoleRepository) ListByUsers(ctx context.Context, companyID string, userIDs []string) (map[string][]domain.Role, error) {
	result := make(map[string][]domain.Role)
	if len(userIDs) == 0 {
		return result, nil
	}

	type row struct {
		UserID      string     `gorm:"column:ur_user_id"`
		ID          string     `gorm:"column:id"`
		CompanyID   string     `gorm:"column:company_id"`
		Code        *string    `gorm:"column:code"`
		Name        string     `gorm:"column:name"`
		Description *string    `gorm:"column:description"`
		IsSystem    bool       `gorm:"column:is_system"`
		Status      string     `gorm:"column:status"`
		Version     int        `gorm:"column:version"`
		CreatedAt   time.Time  `gorm:"column:created_at"`
		UpdatedAt   time.Time  `gorm:"column:updated_at"`
		CreatedBy   *string    `gorm:"column:created_by"`
		UpdatedBy   *string    `gorm:"column:updated_by"`
	}
	var rows []row
	err := dbWithContext(ctx, r.db).
		Table("org.roles AS r").
		Select("ur.user_id AS ur_user_id, r.id, r.company_id, r.code, r.name, r.description, r.is_system, r.status, r.version, r.created_at, r.updated_at, r.created_by, r.updated_by").
		Joins("JOIN org.user_roles ur ON ur.role_id = r.id").
		Where("ur.company_id = ? AND ur.user_id IN ?", companyID, userIDs).
		Order("r.name ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, rw := range rows {
		result[rw.UserID] = append(result[rw.UserID], domain.Role{
			ID:          rw.ID,
			CompanyID:   rw.CompanyID,
			Code:        rw.Code,
			Name:        rw.Name,
			Description: rw.Description,
			IsSystem:    rw.IsSystem,
			Status:      rw.Status,
			Version:     rw.Version,
			CreatedAt:   rw.CreatedAt,
			UpdatedAt:   rw.UpdatedAt,
			CreatedBy:   rw.CreatedBy,
			UpdatedBy:   rw.UpdatedBy,
		})
	}
	return result, nil
}

func (r *userRoleRepository) ListUsersByRole(ctx context.Context, companyID, roleID string, params domain.ListParams) ([]domain.User, int64, error) {
	baseQuery := func() *gorm.DB {
		return dbWithContext(ctx, r.db).
			Table("org.users AS u").
			Joins("JOIN org.user_roles AS ur ON ur.user_id = u.id").
			Where("ur.company_id = ? AND ur.role_id = ?", companyID, roleID)
	}

	var total int64
	if err := baseQuery().Distinct("u.id").Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []userModel
	if err := baseQuery().Select("DISTINCT u.*").Order("u.name ASC").Offset(params.Offset()).Limit(params.PerPage).Find(&models).Error; err != nil {
		return nil, 0, err
	}
	out := make([]domain.User, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, total, nil
}

func (r *userRoleRepository) CountUsersByRoleIDs(ctx context.Context, companyID string, roleIDs []string) (map[string]int, error) {
	counts := make(map[string]int, len(roleIDs))
	if len(roleIDs) == 0 {
		return counts, nil
	}
	type row struct {
		RoleID string `gorm:"column:role_id"`
		Count  int    `gorm:"column:cnt"`
	}
	var rows []row
	err := dbWithContext(ctx, r.db).
		Model(&userRoleModel{}).
		Select("role_id, COUNT(DISTINCT user_id) AS cnt").
		Where("company_id = ? AND role_id IN ?", companyID, roleIDs).
		Group("role_id").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, rw := range rows {
		counts[rw.RoleID] = rw.Count
	}
	return counts, nil
}

func (r *userRoleRepository) CountActiveUsersByRole(ctx context.Context, companyID, roleID string) (int64, error) {
	var count int64
	err := dbWithContext(ctx, r.db).
		Table("org.user_roles ur").
		Joins("JOIN org.users u ON u.id = ur.user_id").
		Where("ur.company_id = ? AND ur.role_id = ? AND u.status = ?", companyID, roleID, domain.UserStatusActive).
		Distinct("ur.user_id").
		Count(&count).Error
	return count, err
}

func (r *userRoleRepository) ReplaceUserRoles(ctx context.Context, companyID, userID string, roleIDs []string, createdBy *string, now time.Time) error {
	db := dbWithContext(ctx, r.db)
	if err := db.Where("company_id = ? AND user_id = ? AND outlet_id IS NULL", companyID, userID).Delete(&userRoleModel{}).Error; err != nil {
		return err
	}
	if len(roleIDs) == 0 {
		return nil
	}
	rows := make([]userRoleModel, 0, len(roleIDs))
	for _, rid := range roleIDs {
		ur := domain.NewUserRole(companyID, userID, rid, nil, createdBy, now)
		rows = append(rows, userRoleModel{
			ID:        ur.ID,
			CompanyID: ur.CompanyID,
			UserID:    ur.UserID,
			RoleID:    ur.RoleID,
			OutletID:  ur.OutletID,
			CreatedAt: ur.CreatedAt,
			CreatedBy: ur.CreatedBy,
		})
	}
	return db.Create(&rows).Error
}

func (r *userRoleRepository) CountActiveOwners(ctx context.Context, companyID string) (int64, error) {
	var count int64
	err := dbWithContext(ctx, r.db).
		Table("org.user_roles ur").
		Joins("JOIN org.roles r ON r.id = ur.role_id").
		Joins("JOIN org.users u ON u.id = ur.user_id").
		Where("ur.company_id = ? AND r.code = ? AND u.status = ?", companyID, domain.BuiltinRoleOwner, domain.UserStatusActive).
		Distinct("ur.user_id").
		Count(&count).Error
	return count, err
}
