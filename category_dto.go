package readme

import "strings"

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
	// Section is "guide", "reference", or a declared guide section. ReadMe
	// returns "guide" here, not "guides".
	Section CategoryType `json:"section,omitempty"`
	// Links contain the `project` URI for the category.
	Links CategoryLinks `json:"links"`
	// URI to this category.
	URI string `json:"uri"`
}

// CategoryPage is a page in a category, as returned by
// CategoryService.ListPages. It holds summary fields only.
//
// See: https://docs.readme.com/main/reference/getcategorypages
type CategoryPage struct {
	// Slug identifies the page. Pass it to GuideService.Get for the "guides"
	// section or ReferenceService.Get for "reference".
	Slug  string `json:"slug"`
	Title string `json:"title"`
	// Category is a URI to the category of the page.
	Category ResourceRef `json:"category"`
	// Parent refers to the parent page. Its URI is empty for a top-level
	// page; see IsTopLevel.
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
// The branch is a path parameter, not part of the body. Title and Section
// are required.
type CategoryCreateParams struct {
	// Title is the title of the category.
	Title string `json:"title" validate:"required"`
	// Section is "guide", "reference", or a declared guide section. Create
	// lowercases and trims it before sending.
	Section CategoryType `json:"section,omitempty" validate:"required"`
}

// CategoryParams holds the request body for Update. Update does not validate
// it. ReadMe documents only `title` and `position` for this body.
//
// See: https://docs.readme.com/main/reference/updatecategory
type CategoryParams struct {
	// Title is the new title of the category. It is always sent, so set it
	// even when the title does not change.
	Title string `json:"title"`
	// Section is sent only when set.
	Section CategoryType `json:"section,omitempty"`
	// Branch is sent only when set.
	Branch string `json:"branch,omitempty"`
}
