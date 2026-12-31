package validator_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/validator"
)

func TestValidator_Struct(t *testing.T) {
	t.Parallel()

	type payload struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,strongpassword"`
	}

	err := validator.Struct(payload{Email: "bad", Password: "weak"})
	require.Error(t, err)

	var fieldErrs validator.FieldErrors
	require.True(t, errors.As(err, &fieldErrs))
	assert.Contains(t, fieldErrs, "email")
	assert.Contains(t, fieldErrs, "password")

	err = validator.Struct(payload{Email: "user@flex-inventory.com", Password: "StrongPassword1!"})
	assert.NoError(t, err)
}

func TestValidator_FieldPaths(t *testing.T) {
	t.Parallel()

	type address struct {
		City string `json:"city" validate:"required"`
	}
	type item struct {
		Qty int `json:"qty" validate:"min=1"`
	}
	type orderPayload struct {
		Name    string  `json:"name" validate:"required"`
		Address address `json:"address"`
		Items   []item  `json:"items" validate:"dive"`
	}

	err := validator.Struct(orderPayload{
		Name:    "",
		Address: address{City: ""},
		Items:   []item{{Qty: 0}, {Qty: 0}},
	})
	require.Error(t, err)

	var fieldErrs validator.FieldErrors
	require.True(t, errors.As(err, &fieldErrs))
	assert.Equal(t, []string{"wajib diisi"}, fieldErrs["name"])
	assert.Equal(t, []string{"wajib diisi"}, fieldErrs["address.city"])
	assert.Equal(t, []string{"minimal 1"}, fieldErrs["items.0.qty"])
	assert.Equal(t, []string{"minimal 1"}, fieldErrs["items.1.qty"])

	t.Run("anonymous root struct with nested slice and primitive dive", func(t *testing.T) {
		t.Parallel()

		type inner struct {
			X string `json:"x" validate:"required"`
		}
		anon := struct {
			Rows []inner  `json:"rows" validate:"required,dive"`
			Tags []string `json:"tags" validate:"dive,min=2"`
		}{
			Rows: []inner{{}, {}},
			Tags: []string{"a"},
		}

		err := validator.Struct(anon)
		require.Error(t, err)

		var errs validator.FieldErrors
		require.True(t, errors.As(err, &errs))
		assert.Equal(t, []string{"wajib diisi"}, errs["rows.0.x"])
		assert.Equal(t, []string{"wajib diisi"}, errs["rows.1.x"])
		assert.Equal(t, []string{"minimal 2 karakter"}, errs["tags.0"])
	})

	t.Run("pointer to named struct", func(t *testing.T) {
		t.Parallel()

		err := validator.Struct(&orderPayload{
			Items: []item{{Qty: 0}},
		})
		require.Error(t, err)

		var errs validator.FieldErrors
		require.True(t, errors.As(err, &errs))
		assert.Equal(t, []string{"minimal 1"}, errs["items.0.qty"])
	})
}

func TestValidator_MessagesWithoutFieldName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		payload   any
		fieldKey  string
		goField   string
		wantExact string
	}{
		{
			name: "required",
			payload: struct {
				FullName string `json:"full_name" validate:"required"`
			}{},
			fieldKey:  "full_name",
			goField:   "FullName",
			wantExact: "wajib diisi",
		},
		{
			name: "email",
			payload: struct {
				UserEmail string `json:"user_email" validate:"email"`
			}{UserEmail: "not-an-email"},
			fieldKey:  "user_email",
			goField:   "UserEmail",
			wantExact: "harus berupa alamat email yang valid",
		},
		{
			name: "uuid",
			payload: struct {
				OutletID string `json:"outlet_id" validate:"uuid"`
			}{OutletID: "bad-uuid"},
			fieldKey:  "outlet_id",
			goField:   "OutletID",
			wantExact: "harus berupa UUID yang valid",
		},
		{
			name: "oneof",
			payload: struct {
				RoleType string `json:"role_type" validate:"oneof=admin staff"`
			}{RoleType: "guest"},
			fieldKey:  "role_type",
			goField:   "RoleType",
			wantExact: "harus salah satu dari: admin staff",
		},
		{
			name: "min string",
			payload: struct {
				SecretKey string `json:"secret_key" validate:"min=8"`
			}{SecretKey: "abc"},
			fieldKey:  "secret_key",
			goField:   "SecretKey",
			wantExact: "minimal 8 karakter",
		},
		{
			name: "max string",
			payload: struct {
				ShortCode string `json:"short_code" validate:"max=4"`
			}{ShortCode: "abcdef"},
			fieldKey:  "short_code",
			goField:   "ShortCode",
			wantExact: "maksimal 4 karakter",
		},
		{
			name: "len string",
			payload: struct {
				PinCode string `json:"pin_code" validate:"len=6"`
			}{PinCode: "123"},
			fieldKey:  "pin_code",
			goField:   "PinCode",
			wantExact: "harus 6 karakter",
		},
		{
			name: "gte string",
			payload: struct {
				LabelText string `json:"label_text" validate:"gte=3"`
			}{LabelText: "ab"},
			fieldKey:  "label_text",
			goField:   "LabelText",
			wantExact: "minimal 3 karakter",
		},
		{
			name: "lte string",
			payload: struct {
				LabelText string `json:"label_text" validate:"lte=3"`
			}{LabelText: "abcd"},
			fieldKey:  "label_text",
			goField:   "LabelText",
			wantExact: "maksimal 3 karakter",
		},
		{
			name: "min slice",
			payload: struct {
				RoleIDs []string `json:"role_ids" validate:"min=2"`
			}{RoleIDs: []string{"r1"}},
			fieldKey:  "role_ids",
			goField:   "RoleIDs",
			wantExact: "minimal 2 item",
		},
		{
			name: "max slice",
			payload: struct {
				RoleIDs []string `json:"role_ids" validate:"max=1"`
			}{RoleIDs: []string{"r1", "r2"}},
			fieldKey:  "role_ids",
			goField:   "RoleIDs",
			wantExact: "maksimal 1 item",
		},
		{
			name: "len slice",
			payload: struct {
				RoleIDs []string `json:"role_ids" validate:"len=2"`
			}{RoleIDs: []string{"r1"}},
			fieldKey:  "role_ids",
			goField:   "RoleIDs",
			wantExact: "harus 2 item",
		},
		{
			name: "min int",
			payload: struct {
				PageSize int `json:"page_size" validate:"min=10"`
			}{PageSize: 5},
			fieldKey:  "page_size",
			goField:   "PageSize",
			wantExact: "minimal 10",
		},
		{
			name: "max int",
			payload: struct {
				PageSize int `json:"page_size" validate:"max=50"`
			}{PageSize: 100},
			fieldKey:  "page_size",
			goField:   "PageSize",
			wantExact: "maksimal 50",
		},
		{
			name: "len int",
			payload: struct {
				FixedNum int `json:"fixed_num" validate:"len=5"`
			}{FixedNum: 3},
			fieldKey:  "fixed_num",
			goField:   "FixedNum",
			wantExact: "harus 5",
		},
		{
			name: "gte int",
			payload: struct {
				MinAmount int `json:"min_amount" validate:"gte=1"`
			}{MinAmount: 0},
			fieldKey:  "min_amount",
			goField:   "MinAmount",
			wantExact: "minimal 1",
		},
		{
			name: "lte int",
			payload: struct {
				MaxAmount int `json:"max_amount" validate:"lte=10"`
			}{MaxAmount: 11},
			fieldKey:  "max_amount",
			goField:   "MaxAmount",
			wantExact: "maksimal 10",
		},
		{
			name: "gte time without param",
			payload: struct {
				StartAt time.Time `json:"start_at" validate:"gte"`
			}{StartAt: time.Now().Add(-time.Hour)},
			fieldKey:  "start_at",
			goField:   "StartAt",
			wantExact: "tidak valid",
		},
		{
			name: "lte time without param",
			payload: struct {
				EndAt time.Time `json:"end_at" validate:"lte"`
			}{EndAt: time.Now().Add(time.Hour)},
			fieldKey:  "end_at",
			goField:   "EndAt",
			wantExact: "tidak valid",
		},
		{
			name: "strongpassword",
			payload: struct {
				NewPassword string `json:"new_password" validate:"strongpassword"`
			}{NewPassword: "weak"},
			fieldKey:  "new_password",
			goField:   "NewPassword",
			wantExact: "harus mengandung minimal 1 huruf besar, 1 angka, dan 1 karakter spesial",
		},
		{
			name: "unlisted tag fallback",
			payload: struct {
				Username string `json:"username" validate:"alphanum"`
			}{Username: "bad user!"},
			fieldKey:  "username",
			goField:   "Username",
			wantExact: "tidak valid",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := validator.Struct(tc.payload)
			require.Error(t, err)

			var fieldErrs validator.FieldErrors
			require.True(t, errors.As(err, &fieldErrs))
			msgs := fieldErrs[tc.fieldKey]
			require.Len(t, msgs, 1)

			assert.Equal(t, tc.wantExact, msgs[0])
			assert.False(t, strings.Contains(strings.ToLower(msgs[0]), strings.ToLower(tc.fieldKey)),
				"message %q must not contain field key %q", msgs[0], tc.fieldKey)
			assert.False(t, strings.Contains(strings.ToLower(msgs[0]), strings.ToLower(tc.goField)),
				"message %q must not contain Go field name %q", msgs[0], tc.goField)
		})
	}
}
