package readme

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

// sectionPattern is the format ReadMe accepts for a section name: "guides",
// "reference", or a guide section that the project declares. It is the
// `section` pattern from ReadMe's OpenAPI definition of the category
// endpoints, for example
// https://docs.readme.com/main/reference/getcategories.
var sectionPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,29}$`)

// validate is the package-wide go-playground/validator instance used to run
// struct-tag-based validation on request DTOs and on the small path-parameter
// DTOs declared in the `*_dto.go` files.
//
// It is configured with a tag-name function that reports field names using
// their `json` tag (falling back to the Go field name when no json tag is
// set), so validation error messages refer to fields by their wire name
// (e.g. "title", "category.uri", "branch", "section") rather than their
// Go identifier.
var validate = func() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return fld.Name
		}
		return name
	})
	return v
}()

// validateBranch ensures the branch path parameter is supplied. All services
// scope their endpoints to a branch.
func validateBranch(branch string) error {
	if branch == "" {
		return errors.New("branch is required")
	}
	return nil
}

// validateSection checks a section name against sectionPattern. The check
// runs on the canonical form (see canonSection), so case and surrounding
// whitespace do not matter.
func validateSection(s CategoryType) error {
	if !sectionPattern.MatchString(canonSection(s)) {
		return errors.New(`section must be 1 to 30 letters, digits, "-" or "_", starting with a letter or digit`)
	}
	return nil
}

// validateCreateSection checks the section of a Create request body. The
// body uses "guide" where category paths use "guides", so it rejects
// "guides" with a hint instead of letting ReadMe reject the request.
func validateCreateSection(s CategoryType) error {
	if canonSection(s) == string(CategoryTypeGuides) {
		return errors.New(`section must be "guide" in a Create request, not "guides"`)
	}
	return validateSection(s)
}

// validateParams runs struct validation on a single value and returns the
// first violation encountered, formatted as a concise message.
func validateParams(v any) error {
	if v == nil {
		return nil
	}
	if err := validate.Struct(v); err != nil {
		return formatValidationError(err)
	}
	return nil
}

// formatValidationError converts the first validator.FieldError into a
// concise message of the form "<json field path> is required" (or, for
// non-required tags, a tag-specific message such as
// "<json field path> must be one of [guides reference]").
//
// We deliberately surface only the first error to keep messages short and
// stable for callers that match on substrings.
func formatValidationError(err error) error {
	var fes validator.ValidationErrors
	if !errors.As(err, &fes) || len(fes) == 0 {
		return err
	}
	fe := fes[0]
	// Drop the top-level struct name from the namespace (e.g.
	// "GuideParams.category.uri" -> "category.uri") so messages stay close
	// to the JSON wire format.
	ns := fe.Namespace()
	if i := strings.IndexByte(ns, '.'); i >= 0 {
		ns = ns[i+1:]
	}
	switch fe.Tag() {
	case "required":
		return fmt.Errorf("%s is required", ns)
	case "oneof":
		return fmt.Errorf("%s must be one of [%s]", ns, fe.Param())
	default:
		if fe.Param() != "" {
			return fmt.Errorf("%s must satisfy %s=%s", ns, fe.Tag(), fe.Param())
		}
		return fmt.Errorf("%s must satisfy %s", ns, fe.Tag())
	}
}
