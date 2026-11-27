package searchsvc

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/localpulse/service/internal/httpx"
)

func TestEmptyPhraseAnswersEmptyResult(t *testing.T) {
	handler := httpx.Handle(NewHandlers(nil).Search)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/search?q=a", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	if body := recorder.Body.String(); body == "" || body == "null\n" {
		t.Fatalf("ciało = %q, chcę pusty wynik z listami", body)
	}
}

func TestSuggestWithoutPhraseIsEmptyList(t *testing.T) {
	handler := httpx.Handle(NewHandlers(nil).Suggest)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/search/suggest?q=", nil))

	if body := recorder.Body.String(); body != "[]\n" {
		t.Fatalf("ciało = %q, chcę []", body)
	}
}
