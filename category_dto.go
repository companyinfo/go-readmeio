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
// longer part of the request body. Title and Section are required.
type CategoryCreateParams struct {
	// Title is the title of the category.
	Title string `json:"title" validate:"required"`
	// Section is "guide", "reference", or a guide section that the project
	// declares. Create sends it in canonical form (see canonSection), the
	// same as the section in category paths.
	Section CategoryType `json:"section,omitempty" validate:"required"`
}

// CategoryParams contains the fields that Update sends in the request body.
// Update does not validate them.
//
// Title is always sent. Section and Branch are sent only when set, but
// ReadMe's update endpoint documents only `title` and `position` in the body.
//
// See: https://docs.readme.com/main/reference/updatecategory
type CategoryParams struct {
	// Title is the new title of the category. It is always sent, so set it
	// even when the title does not change.
	Title string `json:"title"`
	// Section is the section of the category.
	Section CategoryType `json:"section,omitempty"`
	// Branch is the branch of the category.
	Branch string `json:"branch,omitempty"`
}
