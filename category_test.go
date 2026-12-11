package readme

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryClient_Create(t *testing.T) {
	cases := []struct {
		name        string
		section     CategoryType
		wantSection CategoryType
	}{
		{"guide", CategoryTypeGuide, "guide"},
		{"reference", CategoryTypeReference, "reference"},
		{"custom section", "api-docs", "api-docs"},
		{"canonical form", " API-Docs ", "api-docs"},
		{"guides becomes guide", CategoryTypeGuides, "guide"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/branches/v1/categories", r.URL.Path)
				assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))

				body, _ := io.ReadAll(r.Body)
				var got CategoryCreateParams
				assert.NoError(t, json.Unmarshal(body, &got))
				assert.Equal(t, "Intro", got.Title)
				assert.Equal(t, tc.wantSection, got.Section)

				_, _ = w.Write([]byte(`{"data":{"title":"Intro","uri":"/branches/v1/categories/guides/Intro"}}`))
			}))
			defer srv.Close()

			c := newTestClient(t, srv)
			params := CategoryCreateParams{Title: "Intro", Section: tc.section}
			cat, err := c.Categories.Create(context.Background(), "v1", params)
			require.NoError(t, err)
			assert.Equal(t, "Intro", cat.Title)
			assert.Equal(t, "/branches/v1/categories/guides/Intro", cat.URI)
		})
	}
}

func TestCategoryClient_List(t *testing.T) {
	cases := []struct {
		name     string
		section  CategoryType
		wantPath string
	}{
		{"guides", CategoryTypeGuides, "/branches/v1/categories/guides"},
		{"reference", CategoryTypeReference, "/branches/v1/categories/reference"},
		{"custom section", "api-docs_2", "/branches/v1/categories/api-docs_2"},
		{"canonical form", " API-Docs_2 ", "/branches/v1/categories/api-docs_2"},
		{"guide becomes guides", CategoryTypeGuide, "/branches/v1/categories/guides"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, tc.wantPath, r.URL.Path)
				_, _ = w.Write([]byte(`{"data":[{"title":"A","uri":"/a"},{"title":"B","uri":"/b"}]}`))
			}))
			defer srv.Close()

			c := newTestClient(t, srv)
			cats, err := c.Categories.List(context.Background(), "v1", tc.section)
			require.NoError(t, err)
			require.Len(t, cats, 2)
			assert.Equal(t, "A", cats[0].Title)
			assert.Equal(t, "B", cats[1].Title)
		})
	}
}

func TestCategoryClient_GetByTitle(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/branches/v1/categories/guides/Intro", r.URL.Path)
		_, _ = w.Write([]byte(`{"data":{"title":"Intro","section":"guide","uri":"/x"}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	cat, err := c.Categories.GetByTitle(context.Background(), "v1", "guides", "Intro")
	require.NoError(t, err)
	assert.Equal(t, "Intro", cat.Title)
}

func TestCategoryClient_Update(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPatch, r.Method)
		assert.Equal(t, "/branches/v1/categories/guides/Intro", r.URL.Path)
		_, _ = w.Write([]byte(`{"data":{"title":"Intro2","section":"guide","uri":"/x"}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	cat, err := c.Categories.Update(context.Background(), "v1", "guides", "Intro", CategoryParams{Title: "Intro2"})
	require.NoError(t, err)
	assert.Equal(t, "Intro2", cat.Title)
}

func TestCategoryClient_Update_Body(t *testing.T) {
	cases := []struct {
		name     string
		params   CategoryParams
		wantBody string
	}{
		{"title", CategoryParams{Title: "Intro2"}, `{"title":"Intro2"}`},
		{"empty params", CategoryParams{}, `{}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				assert.JSONEq(t, tc.wantBody, string(body))
				_, _ = w.Write([]byte(`{"data":{"title":"Intro","section":"guide","uri":"/x"}}`))
			}))
			defer srv.Close()

			c := newTestClient(t, srv)
			_, err := c.Categories.Update(context.Background(), "v1", "guides", "Intro", tc.params)
			require.NoError(t, err)
		})
	}
}

func TestCategoryClient_Delete(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/branches/v1/categories/guides/Intro", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	assert.NoError(t, c.Categories.Delete(context.Background(), "v1", "guides", "Intro"))
}

func TestCategoryClient_ListPages(t *testing.T) {
	cases := []struct {
		name string
		body string
		want []CategoryPage
	}{
		{
			name: "nested pages",
			body: `{
				"total": 2,
				"data": [
					{
						"slug": "pets",
						"title": "Pets",
						"category": {"uri": "/branches/v1/categories/reference/My%20Service"},
						"parent": {"uri": null},
						"uri": "/branches/v1/reference/pets",
						"updated_at": "2026-12-01T10:00:00.000Z"
					},
					{
						"slug": "get_pet-1",
						"title": "Get a pet",
						"category": {"uri": "/branches/v1/categories/reference/My%20Service"},
						"parent": {"uri": "/branches/v1/reference/pets"},
						"uri": "/branches/v1/reference/get_pet-1",
						"updated_at": "2026-12-02T10:00:00.000Z"
					}
				]
			}`,
			want: []CategoryPage{
				{
					Slug:      "pets",
					Title:     "Pets",
					Category:  ResourceRef{URI: "/branches/v1/categories/reference/My%20Service"},
					URI:       "/branches/v1/reference/pets",
					UpdatedAt: "2026-12-01T10:00:00.000Z",
				},
				{
					Slug:      "get_pet-1",
					Title:     "Get a pet",
					Category:  ResourceRef{URI: "/branches/v1/categories/reference/My%20Service"},
					Parent:    ResourceRef{URI: "/branches/v1/reference/pets"},
					URI:       "/branches/v1/reference/get_pet-1",
					UpdatedAt: "2026-12-02T10:00:00.000Z",
				},
			},
		},
		{
			name: "empty category",
			body: `{"total": 0, "data": []}`,
			want: []CategoryPage{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/branches/v1/categories/reference/My Service/pages", r.URL.Path)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			c := newTestClient(t, srv)
			pages, err := c.Categories.ListPages(context.Background(), "v1", CategoryTypeReference, "My Service")
			require.NoError(t, err)
			// assert.Equal treats an empty slice and nil as different, so the
			// "empty category" case also checks for a non-nil result.
			assert.Equal(t, tc.want, pages)
		})
	}
}

func TestCategoryClient_ListPages_NotFound(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"status":404,"title":"Not Found","detail":"category not found"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Categories.ListPages(context.Background(), "v1", CategoryTypeReference, "Missing")
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusNotFound, apiErr.Status)
}

func TestCategoryClient_ListPages_TitleEscaping(t *testing.T) {
	cases := []struct {
		name     string
		title    string
		wantPath string
	}{
		{"space", "My Service", "/branches/v1/categories/guides/My%20Service/pages"},
		{"slash", "A/B", "/branches/v1/categories/guides/A%2FB/pages"},
		{"percent and question mark", "50% off?", "/branches/v1/categories/guides/50%25%20off%3F/pages"},
		{"hash and non-ASCII", "Ünïcode#1", "/branches/v1/categories/guides/%C3%9Cn%C3%AFcode%231/pages"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
				// r.URL.Path is decoded, so it cannot tell "A/B" from "A%2FB".
				assert.Equal(t, tc.wantPath, r.URL.EscapedPath())
				_, _ = w.Write([]byte(`{"total":0,"data":[]}`))
			}))
			defer srv.Close()

			c := newTestClient(t, srv)
			_, err := c.Categories.ListPages(context.Background(), "v1", CategoryTypeGuides, tc.title)
			require.NoError(t, err)
		})
	}
}

func TestCategoryClient_APIError(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"status":422,"title":"Validation","detail":"bad","errors":[{"key":"title","message":"required"}]}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Categories.Create(context.Background(), "v1", CategoryCreateParams{Title: "x", Section: CategoryTypeGuide})
	require.Error(t, err)
	apiErr, ok := err.(*APIError)
	require.True(t, ok, "expected *APIError, got %T", err)
	assert.Equal(t, 422, apiErr.Status)
	require.Len(t, apiErr.Errors, 1)
	assert.Equal(t, "title", apiErr.Errors[0].Key)
}

func TestCategoryClient_Validation(t *testing.T) {
	// Validation errors must return before any request is sent, so the
	// server fails the test on every request.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	cases := []struct {
		name string
		fn   func() error
		want string
	}{
		{"create empty branch", func() error {
			_, e := c.Categories.Create(context.Background(), "", CategoryCreateParams{Title: "t", Section: CategoryTypeGuide})
			return e
		}, "branch"},
		{"create empty title", func() error {
			_, e := c.Categories.Create(context.Background(), "v1", CategoryCreateParams{Section: CategoryTypeGuide})
			return e
		}, "title"},
		{"create bad section", func() error {
			_, e := c.Categories.Create(context.Background(), "v1", CategoryCreateParams{Title: "t", Section: "bad section"})
			return e
		}, "section"},
		{"create blank section", func() error {
			_, e := c.Categories.Create(context.Background(), "v1", CategoryCreateParams{Title: "t", Section: "  "})
			return e
		}, "section is required"},
		{"get bad section", func() error {
			_, e := c.Categories.List(context.Background(), "v1", "bad section")
			return e
		}, "section"},
		{"get-by-title empty title", func() error {
			_, e := c.Categories.GetByTitle(context.Background(), "v1", "guides", "")
			return e
		}, "title"},
		{"list-pages empty branch", func() error {
			_, e := c.Categories.ListPages(context.Background(), "", "reference", "t")
			return e
		}, "branch"},
		{"list-pages empty title", func() error {
			_, e := c.Categories.ListPages(context.Background(), "v1", "reference", "")
			return e
		}, "title"},
		{"list-pages bad section", func() error {
			_, e := c.Categories.ListPages(context.Background(), "v1", "bad section", "t")
			return e
		}, "section"},
		{"delete empty title", func() error {
			return c.Categories.Delete(context.Background(), "v1", "guides", "")
		}, "title"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.fn()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestCategoryPage_IsTopLevel(t *testing.T) {
	cases := []struct {
		name   string
		parent ResourceRef
		want   bool
	}{
		{"no parent", ResourceRef{}, true},
		{"nested", ResourceRef{URI: "/branches/v1/reference/pets"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, CategoryPage{Parent: tc.parent}.IsTopLevel())
		})
	}
}

func TestValidateSection(t *testing.T) {
	valid := []CategoryType{
		CategoryTypeGuides,
		CategoryTypeReference,
		"api-docs_2",
		" Guides ", // Checked in canonical form.
		"0",
		CategoryType(strings.Repeat("a", 30)),
	}
	for _, section := range valid {
		t.Run(fmt.Sprintf("valid %q", section), func(t *testing.T) {
			assert.NoError(t, validateSection(section))
		})
	}

	invalid := []CategoryType{
		"",
		"bad section",
		"-docs",
		"_docs",
		"docs/v2",
		CategoryType(strings.Repeat("a", 31)),
	}
	for _, section := range invalid {
		t.Run(fmt.Sprintf("invalid %q", section), func(t *testing.T) {
			assert.ErrorContains(t, validateSection(section), "section")
		})
	}
}
