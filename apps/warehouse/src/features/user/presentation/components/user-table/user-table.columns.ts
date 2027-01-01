import { formatDateTime } from '@seduhan/web-core';
import { createDataTableColumnHelper, DataTableColumnHeader, renderComponent } from '@seduhan/ui';
import type { User } from '../../../domain/user.entity';
import UserStatusBadge from './UserStatusBadge.svelte';

const columnHelper = createDataTableColumnHelper<User>();

export const userColumns = columnHelper.columns([
	columnHelper.accessor('name', {
		header: ({ column }) => renderComponent(DataTableColumnHeader, { column, title: 'Nama' })
	}),
	columnHelper.accessor('username', {
		header: ({ column }) => renderComponent(DataTableColumnHeader, { column, title: 'Username' })
	}),
	columnHelper.accessor('email', {
		header: 'Email',
		enableSorting: false,
		cell: ({ getValue }) => getValue() ?? '—'
	}),
	columnHelper.accessor('roles', {
		header: 'Role',
		enableSorting: false,
		cell: ({ getValue }) => {
			const roles = getValue();
			return roles.length > 0 ? roles.map((role) => role.name).join(', ') : '—';
		}
	}),
	columnHelper.accessor('status', {
		header: 'Status',
		enableSorting: false,
		cell: ({ getValue }) => renderComponent(UserStatusBadge, { status: getValue() })
	}),
	columnHelper.accessor('lastLoginAt', {
		id: 'last_login_at',
		header: ({ column }) =>
			renderComponent(DataTableColumnHeader, { column, title: 'Login terakhir' }),
		cell: ({ getValue }) => {
			const value = getValue();
			return value ? formatDateTime(value) : 'Belum pernah';
		}
	})
]);
