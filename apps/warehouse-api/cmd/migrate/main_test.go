package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMigrateArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		appEnv  string
		want    migrateCommand
		wantErr bool
	}{
		{
			name:   "up",
			args:   []string{"up"},
			appEnv: "development",
			want:   migrateCommand{action: actionUp},
		},
		{
			name:   "status",
			args:   []string{"status"},
			appEnv: "production",
			want:   migrateCommand{action: actionStatus},
		},
		{
			name:   "down in development",
			args:   []string{"down", "platform", "1"},
			appEnv: "development",
			want:   migrateCommand{action: actionDown, module: "platform", steps: 1},
		},
		{
			name:   "force in development",
			args:   []string{"force", "platform", "20261226090000"},
			appEnv: "development",
			want:   migrateCommand{action: actionForce, module: "platform", version: 20261226090000},
		},
		{
			name:    "down refused in production",
			args:    []string{"down", "platform", "1"},
			appEnv:  "production",
			wantErr: true,
		},
		{
			name:   "down allowed in production with flag",
			args:   []string{"down", "platform", "1", "--yes-production"},
			appEnv: "production",
			want:   migrateCommand{action: actionDown, module: "platform", steps: 1},
		},
		{
			name:    "force refused in production",
			args:    []string{"force", "platform", "1"},
			appEnv:  "production",
			wantErr: true,
		},
		{
			name:   "force allowed in production with flag before subcommand",
			args:   []string{"--yes-production", "force", "platform", "1"},
			appEnv: "production",
			want:   migrateCommand{action: actionForce, module: "platform", version: 1},
		},
		{
			name:    "empty args",
			args:    nil,
			appEnv:  "development",
			wantErr: true,
		},
		{
			name:    "unknown subcommand",
			args:    []string{"reset"},
			appEnv:  "development",
			wantErr: true,
		},
		{
			name:    "unknown flag",
			args:    []string{"up", "--unknown"},
			appEnv:  "development",
			wantErr: true,
		},
		{
			name:    "up with extra arg",
			args:    []string{"up", "platform"},
			appEnv:  "development",
			wantErr: true,
		},
		{
			name:    "status with extra arg",
			args:    []string{"status", "platform"},
			appEnv:  "development",
			wantErr: true,
		},
		{
			name:    "down missing args",
			args:    []string{"down", "platform"},
			appEnv:  "development",
			wantErr: true,
		},
		{
			name:    "down zero steps",
			args:    []string{"down", "platform", "0"},
			appEnv:  "development",
			wantErr: true,
		},
		{
			name:    "down non-numeric steps",
			args:    []string{"down", "platform", "abc"},
			appEnv:  "development",
			wantErr: true,
		},
		{
			name:    "force missing args",
			args:    []string{"force", "platform"},
			appEnv:  "development",
			wantErr: true,
		},
		{
			name:    "force non-numeric version",
			args:    []string{"force", "platform", "abc"},
			appEnv:  "development",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseMigrateArgs(tc.args, tc.appEnv)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
