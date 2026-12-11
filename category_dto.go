package readme

import (
	"errors"
	"regexp"
	"strings"
)

// sectionPattern is the format ReadMe accepts for a section name: "guides",
// "reference", or a guide section that the project declares.
var sectionPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,29}$`)

// validateSection checks a section path parameter. It accepts "guides",
// "reference", or the name of a guide section that the project declares. The
// check runs on the canonical form (see canonSection), so case and surrounding
// whitespace do not matter. It returns an error when the input is empty or
// does not match sectionPattern.
func validateSection(s CategoryType) error {
	if !sectionPattern.MatchString(canonSection(s)) {
		return errors.New("section must be guides, reference or a declared guide section matching " + sectionPattern.String())
	}
	return nil
}

// canonSection returns the canonical lowercase form of a CategoryType,
// trimmed of surrounding whitespace. It produces the exact spelling
// expected by the ReadMe API in the URL.
func canonSection(s CategoryType) string {
	return strings.ToLower(strings.TrimSpace(string(s)))
}

// CategoryType identifies the section a category belongs to in ReadMe API v2.
//
// In v2 the section is supplied as a path parameter (or in the request body
// when creating a category). Path parameters accept "guides", "reference", or
// a guide section that the project declares. The Create request body uses
// "guide" instead of "guides".
type CategoryType string

const (
	// CategoryTypeReference represents the API Reference section.
	CategoryTypeReference CategoryType = "reference"
	// CategoryTypeGuides represents the Guides (knowledge base) section.
	CategoryTypeGuides CategoryType = "guides"
	// CategoryTypeGuide is used for the Create Category endpoint
	CategoryTypeGuide CategoryType = "guide"
)

// Category models a category returned by the ReadMe API v2.
//
// See: https://docs.readme.com/main/reference/getcategory
type Category struct {
	// Title is the display title of the category and also serves as its unique
	// resource identifier within a (branch, section) pair in API v2.
	Title string `json:"title"`
	// Section is "guide", "reference", or a guide section that the project
	// declares. Note that ReadMe returns "guide" here, not "guides".
	Section CategoryType `json:"section,omitempty"`
	// Links contain the `project` URI for the category.
	Links CategoryLinks `json:"links"`
	// URI to this category.
	URI string `json:"uri"`
}

// CategoryPage models a page in a category, as returned by the category pages
// endpoint. It is a summary. To get the content and other details of a page
// in the "guides" section, fetch it by Slug with GuideService.Get. For a page
// in the "reference" section, use ReferenceService.Get.
//
// See: https://docs.readme.com/main/reference/getcategorypages
type CategoryPage struct {
	// Slug is the URL slug of the page.
	Slug string `json:"slug"`
	// Title is the title of the page.
	Title string `json:"title"`
	// Category is a URI to the category of the page.
	Category ResourceRef `json:"category"`
	// Parent is a URI to the parent page. ReadMe always sends it, with an
	// empty URI for a top-level page. Use IsTopLevel to check for that.
	Parent ResourceRef `json:"parent"`
	// URI is a URI to the page resource.
	URI string `json:"uri"`
	// UpdatedAt is the time the page was last updated, as an ISO 8601
	// date-time.
	UpdatedAt string `json:"updated_at"`
}

// IsTopLevel reports whether the page sits directly in its category, without
// a parent page.
func (p CategoryPage) IsTopLevel() bool {
	return p.Parent.URI == ""
}

// CategoryLinks models the `links` block on a category.
type CategoryLinks struct {
	Project string `json:"project"`
}

// CategoryCreateParams contains the fields used when creating a category
// via the ReadMe API v2.
//
// Note: in v2 the version/branch is supplied as a path parameter and is no
// longer part of the request body. Validation tags (consumed by
// go-playground/validator) describe the requirements for the **Create**
// endpoint: `title` is required and `section` must be "guide", "reference",
// or a guide section that the project declares.
type CategoryCreateParams struct {
	// Title is the title of the category.
	Title string `json:"title" validate:"required"`
	// Section is "guide", "reference", or a guide section that the project
	// declares. It is sent as given, so it must already be lowercase.
	Section CategoryType `json:"section,omitempty" validate:"required,section"`
}

// CategoryParams contains the fields for all the category endpoints except Create. For some reason the Create endpoint has some minor differences
// via the ReadMe API v2.
//
// Note: in v2 the version/branch is supplied as a path parameter and is no
// longer part of the request body. Validation tags (consumed by
// go-playground/validator) describe the requirements for the **Create**
// endpoint: `title` is required and `section` must be one of "guides" or
// "reference".
type CategoryParams struct {
	// Title is the title of the category.
	Title string `json:"title" validate:"required"`
	// Section is "guides" or "reference". Required on Create; optional on Update.
	Section CategoryType `json:"section,omitempty" validate:"required,oneof=guides reference"`
	// Branch is the branch to which the category belongs. Required on Create; optional on Update.
	Branch string `json:"branch,omitempty"`
}
