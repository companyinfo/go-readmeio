package readme

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryClient_Create(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/branches/v1/categories", r.URL.Path)
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))

		body, _ := io.ReadAll(r.Body)
		var got CategoryCreateParams
		require.NoError(t, json.Unmarshal(body, &got))
		assert.Equal(t, "Intro", got.Title)
		assert.Equal(t, CategoryTypeGuide, got.Section)

		_, _ = w.Write([]byte(`{"data":{"title":"Intro","section":"guides","uri":"/categories/guides/intro"}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	cat, err := c.Categories.Create(context.Background(), "v1", CategoryCreateParams{Title: "Intro", Section: CategoryTypeGuide})
	require.NoError(t, err)
	assert.Equal(t, "Intro", cat.Title)
	assert.Equal(t, "/categories/guides/intro", cat.URI)
}

func TestCategoryClient_List(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/branches/v1/categories/guides", r.URL.Path)
		_, _ = w.Write([]byte(`{"data":[{"title":"A","section":"guides","uri":"/a"},{"title":"B","section":"guides","uri":"/b"}]}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	cats, err := c.Categories.List(context.Background(), "v1", "guides")
	require.NoError(t, err)
	require.Len(t, cats, 2)
	assert.Equal(t, "A", cats[0].Title)
	assert.Equal(t, "B", cats[1].Title)
}

func TestCategoryClient_List_CustomSection(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/branches/v1/categories/api-docs_2", r.URL.Path)
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Categories.List(context.Background(), "v1", " API-Docs_2 ")
	require.NoError(t, err)
}

func TestCategoryClient_Create_CustomSection(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var got CategoryCreateParams
		require.NoError(t, json.Unmarshal(body, &got))
		assert.Equal(t, CategoryType("api-docs"), got.Section)
		_, _ = w.Write([]byte(`{"data":{"title":"Intro","section":"api-docs","uri":"/x"}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Categories.Create(context.Background(), "v1", CategoryCreateParams{Title: "Intro", Section: "api-docs"})
	require.NoError(t, err)
}

func TestCategoryClient_GetByTitle(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/branches/v1/categories/guides/Intro", r.URL.Path)
		_, _ = w.Write([]byte(`{"data":{"title":"Intro","section":"guides","uri":"/x"}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	cat, err := c.Categories.GetByTitle(context.Background(), "v1", "guides", "Intro")
	require.NoError(t, err)
	assert.Equal(t, "Intro", cat.Title)
}

func TestCategoryClient_ListPages(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/branches/v1/categories/reference/My Service/pages", r.URL.Path)
		_, _ = w.Write([]byte(`{"total":2,"data":[
			{"slug":"pets","title":"Pets","category":{"uri":"/branches/v1/categories/reference/My%20Service"},"parent":{"uri":null},"uri":"/branches/v1/reference/pets","updated_at":"2026-12-01T10:00:00.000Z"},
			{"slug":"get_pet-1","title":"Get a pet","category":{"uri":"/branches/v1/categories/reference/My%20Service"},"parent":{"uri":"/branches/v1/reference/pets"},"uri":"/branches/v1/reference/get_pet-1","updated_at":"2026-12-01T10:00:00.000Z"}
		]}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	pages, err := c.Categories.ListPages(context.Background(), "v1", CategoryTypeReference, "My Service")
	require.NoError(t, err)
	require.Len(t, pages, 2)

	assert.Equal(t, "pets", pages[0].Slug)
	assert.Empty(t, pages[0].Parent.URI)
	assert.True(t, pages[0].IsTopLevel())

	assert.Equal(t, "get_pet-1", pages[1].Slug)
	assert.Equal(t, "Get a pet", pages[1].Title)
	assert.Equal(t, "/branches/v1/categories/reference/My%20Service", pages[1].Category.URI)
	assert.Equal(t, "/branches/v1/reference/pets", pages[1].Parent.URI)
	assert.False(t, pages[1].IsTopLevel())
	assert.Equal(t, "/branches/v1/reference/get_pet-1", pages[1].URI)
	assert.Equal(t, "2026-12-01T10:00:00.000Z", pages[1].UpdatedAt)
}

func TestCategoryClient_ListPages_Empty(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"total":0,"data":[]}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	pages, err := c.Categories.ListPages(context.Background(), "v1", CategoryTypeGuides, "Empty")
	require.NoError(t, err)
	assert.NotNil(t, pages)
	assert.Empty(t, pages)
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

func TestCategoryClient_Update(t *testing.T) {
	srv := httptest.NewServer(jsonHandler(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPatch, r.Method)
		assert.Equal(t, "/branches/v1/categories/guides/Intro", r.URL.Path)
		_, _ = w.Write([]byte(`{"data":{"title":"Intro2","section":"guides","uri":"/x"}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	cat, err := c.Categories.Update(context.Background(), "v1", "guides", "Intro", CategoryParams{Title: "Intro2"})
	require.NoError(t, err)
	assert.Equal(t, "Intro2", cat.Title)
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
	c, _ := New("k")
	cases := []struct {
		name string
		fn   func() error
		want string
	}{
		{"create empty branch", func() error {
			_, e := c.Categories.Create(context.Background(), "", CategoryCreateParams{Title: "t", Section: CategoryTypeGuides})
			return e
		}, "branch"},
		{"create empty title", func() error {
			_, e := c.Categories.Create(context.Background(), "v1", CategoryCreateParams{Section: CategoryTypeGuides})
			return e
		}, "title"},
		{"create bad section", func() error {
			_, e := c.Categories.Create(context.Background(), "v1", CategoryCreateParams{Title: "t", Section: "bad section"})
			return e
		}, "section"},
		{"create uppercase section", func() error {
			_, e := c.Categories.Create(context.Background(), "v1", CategoryCreateParams{Title: "t", Section: "Guide"})
			return e
		}, "section"},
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
