package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSearchWebKeenable(t *testing.T) {
	var gotKey string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("X-API-Key")
		require.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
		_, _ = w.Write([]byte(`{"query":"q","mode":"pro","results":[
			{"title":"A","url":"https://a.example","snippet":"sa"},
			{"title":"","url":"https://empty.example","snippet":""},
			{"title":"B","url":"https://b.example","snippet":"sb"}]}`))
	}))
	defer srv.Close()

	cfg := AIConfig{WebSearchProvider: "keenable", WebSearchAPIKey: "kn-test", WebSearchEndpoint: srv.URL, WebSearchTopK: 2}
	results, err := searchWeb(context.Background(), cfg, "退货政策")
	require.NoError(t, err)
	require.Equal(t, "kn-test", gotKey)
	require.Equal(t, "退货政策", gotBody["query"])
	require.Equal(t, float64(2), gotBody["max_results"])
	require.Equal(t, []webSearchResult{
		{Title: "A", Link: "https://a.example", Snippet: "sa"},
		{Title: "B", Link: "https://b.example", Snippet: "sb"},
	}, results)
}

func TestSearchWebKeenableRequiresKey(t *testing.T) {
	_, err := searchWeb(context.Background(), AIConfig{WebSearchProvider: "keenable"}, "q")
	require.Error(t, err)
}

func TestSearchWebDefaultsToSerper(t *testing.T) {
	var gotKey string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("X-API-KEY")
		require.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
		_, _ = w.Write([]byte(`{"organic":[{"title":"S","link":"https://s.example","snippet":"ss"}]}`))
	}))
	defer srv.Close()

	cfg := AIConfig{WebSearchAPIKey: "serper-test", WebSearchEndpoint: srv.URL}
	results, err := searchWeb(context.Background(), cfg, "q")
	require.NoError(t, err)
	require.Equal(t, "serper-test", gotKey)
	require.Equal(t, "q", gotBody["q"])
	require.Equal(t, float64(3), gotBody["num"])
	require.Equal(t, []webSearchResult{{Title: "S", Link: "https://s.example", Snippet: "ss"}}, results)
}

func TestSearchWebUnknownProvider(t *testing.T) {
	_, err := searchWeb(context.Background(), AIConfig{WebSearchProvider: "nope", WebSearchAPIKey: "k"}, "q")
	require.Error(t, err)
}
