package news

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIndexRendersBasePathAndDocs(t *testing.T) {
	a := New(nil, "/apps/news/")
	rec := httptest.NewRecorder()
	a.handleIndex(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	body := rec.Body.String()
	if !strings.Contains(body, `<base href="/apps/news/">`) {
		t.Errorf("base href missing from index")
	}
	if !strings.Contains(body, string(RenderDocsHTML(NewsAPIDoc))) {
		t.Errorf("docs HTML missing from index")
	}
	if !strings.HasSuffix(strings.TrimSpace(body), "</html>") {
		t.Errorf("index did not render to its end")
	}
}
