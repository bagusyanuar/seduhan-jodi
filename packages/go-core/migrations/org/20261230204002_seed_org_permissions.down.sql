DELETE FROM org.builtin_role_permissions
WHERE role_code = 'admin'
  AND permission_code IN (
    'org.user.view',
    'org.user.manage',
    'org.user.reset_password',
    'org.role.view',
    'org.role.manage',
    'org.login_history.view',
    'org.company.manage'
  );

DELETE FROM org.builtin_roles
WHERE code IN (
    'owner',
    'admin',
    'warehouse_staff',
    'purchasing',
    'sales_admin',
    'finance'
);

DELETE FROM org.permissions
WHERE code IN (
    'org.user.view',
    'org.user.manage',
    'org.user.reset_password',
    'org.role.view',
    'org.role.manage',
    'org.login_history.view',
    'org.company.manage',
    'org.company_tax.manage'
);
