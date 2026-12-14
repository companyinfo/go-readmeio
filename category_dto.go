package readme

import "strings"

// canonSection returns the section in lowercase, without surrounding whitespace.
func canonSection(section CategoryType) string {
	return strings.ToLower(strings.TrimSpace(string(section)))
}

// pathSection returns the section lowercased and trimmed, with "guide"
// turned into "guides".
func pathSection(section CategoryType) string {
	canon := canonSection(section)
	if canon == string(CategoryTypeGuide) {
		return string(CategoryTypeGuides)
	}
	return canon
}

// bodySection returns the section lowercased and trimmed, with "guides"
// turned into "guide".
func bodySection(section CategoryType) CategoryType {
	canon := CategoryType(canonSection(section))
	if canon == CategoryTypeGuides {
		return CategoryTypeGuide
	}
	return canon
}

// CategoryType is the section of a category: "guides", "reference", or a
// guide section that the project declares. A section is 1 to 30 lowercase
// letters, digits, "-" or "_", starting with a letter or digit.
//
// ReadMe calls the Guides section "guides" in paths, but "guide" in the
// Create body and in Category.Section. Every CategoryService method accepts
// both. The client lowercases and trims the section and sends the form that
// each path and the Create body expect.
type CategoryType string

const (
	// CategoryTypeReference is the API Reference section.
	CategoryTypeReference CategoryType = "reference"
	// CategoryTypeGuides is the Guides section, as named in paths.
	CategoryTypeGuides CategoryType = "guides"
	// CategoryTypeGuide is the Guides section, as named in the Create body
	// and in Category.Section.
	CategoryTypeGuide CategoryType = "guide"
)

// Category models a category returned by the ReadMe API v2.
//
// See: https://docs.readme.com/main/reference/getcategory
type Category struct {
	// Title is the display title of the category and also serves as its unique
	// resource identifier within a (branch, section) pair in API v2.
	Title string `json:"title"`
	// Section is "guide", "reference", or a declared guide section. It can
	// be passed back to any CategoryService method.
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
	// Slug identifies the page. Pass it to ReferenceService.Get for the
	// "reference" section, or to GuideService.Get for any other section.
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
	// Section is the section of the category. See CategoryType.
	Section CategoryType `json:"section,omitempty" validate:"required"`
}

// CategoryParams holds the request body for Update. Update sends it as
// given, without validation, and sends only the fields that are set.
//
// See: https://docs.readme.com/main/reference/updatecategory
type CategoryParams struct {
	// Title is the new title of the category.
	Title string `json:"title,omitempty"`
	// Section is not part of ReadMe's documented Update body. Update does
	// not convert it as described in CategoryType.
	Section CategoryType `json:"section,omitempty"`
	// Branch is not part of ReadMe's documented Update body.
	Branch string `json:"branch,omitempty"`
}
