package validator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/locales/id"
	ut "github.com/go-playground/universal-translator"
	govalidator "github.com/go-playground/validator/v10"
	idtranslations "github.com/go-playground/validator/v10/translations/id"
)

var (
	strongPasswordUpperRe   = regexp.MustCompile(`[A-Z]`)
	strongPasswordDigitRe   = regexp.MustCompile(`[0-9]`)
	strongPasswordSpecialRe = regexp.MustCompile(`[^A-Za-z0-9]`)
)

var (
	validate *govalidator.Validate
	trans    ut.Translator

	namespaceReplacer = strings.NewReplacer("[", ".", "]", "")
)

var customTranslatedTags = map[string]struct{}{
	"required":       {},
	"email":          {},
	"uuid":           {},
	"oneof":          {},
	"min":            {},
	"max":            {},
	"len":            {},
	"gte":            {},
	"lte":            {},
	"strongpassword": {},
}

func init() {
	validate = govalidator.New(govalidator.WithRequiredStructEnabled())

	// Resolve JSON tag name instead of Go struct field name
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name, _, _ := strings.Cut(fld.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			return fld.Name
		}
		return name
	})

	idLocale := id.New()
	uni := ut.New(idLocale, idLocale)
	trans, _ = uni.GetTranslator("id")

	if err := idtranslations.RegisterDefaultTranslations(validate, trans); err != nil {
		panic(fmt.Errorf("validator: failed to register id translations: %w", err))
	}

	// strongpassword tag: min 1 uppercase, 1 digit, 1 special character
	if err := validate.RegisterValidation("strongpassword", validateStrongPassword); err != nil {
		panic(fmt.Errorf("validator: failed to register strongpassword tag: %w", err))
	}

	registerCustomTranslations()
}

func validateStrongPassword(fl govalidator.FieldLevel) bool {
	val := fl.Field().String()
	return strongPasswordUpperRe.MatchString(val) &&
		strongPasswordDigitRe.MatchString(val) &&
		strongPasswordSpecialRe.MatchString(val)
}

func registerCustomTranslations() {
	simple := map[string]string{
		"required":       "wajib diisi",
		"email":          "harus berupa alamat email yang valid",
		"uuid":           "harus berupa UUID yang valid",
		"strongpassword": "harus mengandung minimal 1 huruf besar, 1 angka, dan 1 karakter spesial",
	}
	for tag, msg := range simple {
		text := msg
		if err := validate.RegisterTranslation(
			tag,
			trans,
			func(ut ut.Translator) error {
				return ut.Add(tag, text, true)
			},
			func(ut ut.Translator, _ govalidator.FieldError) string {
				t, _ := ut.T(tag)
				return t
			},
		); err != nil {
			panic(fmt.Errorf("validator: failed to register %s translation: %w", tag, err))
		}
	}

	if err := validate.RegisterTranslation(
		"oneof",
		trans,
		func(ut ut.Translator) error {
			return ut.Add("oneof", "harus salah satu dari: {0}", true)
		},
		func(ut ut.Translator, fe govalidator.FieldError) string {
			t, _ := ut.T("oneof", fe.Param())
			return t
		},
	); err != nil {
		panic(fmt.Errorf("validator: failed to register oneof translation: %w", err))
	}

	rangeTags := []string{"min", "max", "len", "gte", "lte"}
	for _, tag := range rangeTags {
		tName := tag
		if err := validate.RegisterTranslation(
			tName,
			trans,
			func(ut ut.Translator) error {
				if err := ut.Add(tName+"_string", rangeTemplate(tName, "string"), true); err != nil {
					return err
				}
				if err := ut.Add(tName+"_items", rangeTemplate(tName, "items"), true); err != nil {
					return err
				}
				return ut.Add(tName+"_number", rangeTemplate(tName, "number"), true)
			},
			func(ut ut.Translator, fe govalidator.FieldError) string {
				if fe.Param() == "" {
					return "tidak valid"
				}
				key := tName + "_number"
				switch fe.Kind() {
				case reflect.String:
					key = tName + "_string"
				case reflect.Slice, reflect.Array, reflect.Map:
					key = tName + "_items"
				}
				t, _ := ut.T(key, fe.Param())
				return t
			},
		); err != nil {
			panic(fmt.Errorf("validator: failed to register %s translation: %w", tName, err))
		}
	}
}

func rangeTemplate(tag, kind string) string {
	prefix := "minimal"
	switch tag {
	case "max", "lte":
		prefix = "maksimal"
	case "len":
		prefix = "harus"
	}

	switch kind {
	case "string":
		return prefix + " {0} karakter"
	case "items":
		return prefix + " {0} item"
	default:
		return prefix + " {0}"
	}
}

// FieldErrors maps a JSON field path to its validation error messages.
type FieldErrors map[string][]string

func (fe FieldErrors) Error() string {
	messages := make([]string, 0, len(fe))
	for field, errs := range fe {
		messages = append(messages, fmt.Sprintf("%s: %s", field, strings.Join(errs, ", ")))
	}
	return strings.Join(messages, "; ")
}

// Struct validates s against its struct tags.
func Struct(s any) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var validationErrs govalidator.ValidationErrors
	if !errors.As(err, &validationErrs) {
		return err
	}

	rootName := structTypeName(s)
	fieldErrs := make(FieldErrors)
	for _, fe := range validationErrs {
		path := fieldPath(fe.Namespace(), fe.Field(), rootName)
		msg := "tidak valid"
		if _, ok := customTranslatedTags[fe.Tag()]; ok {
			msg = fe.Translate(trans)
		}
		fieldErrs[path] = append(fieldErrs[path], msg)
	}
	return fieldErrs
}

func structTypeName(s any) string {
	t := reflect.TypeOf(s)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil {
		return ""
	}
	return t.Name()
}

func fieldPath(namespace, fallback, rootName string) string {
	if rootName != "" {
		if rest, ok := strings.CutPrefix(namespace, rootName+"."); ok {
			namespace = rest
		}
	}
	if namespace == "" {
		return fallback
	}
	return strings.TrimPrefix(namespaceReplacer.Replace(namespace), ".")
}
