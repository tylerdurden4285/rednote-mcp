package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// 这些请求都应在碰到浏览器之前就被拒绝。
func TestNoteEndpointsRejectBadRequests(t *testing.T) {
	router := setupRoutes(NewAppServer(NewXiaohongshuService(), ""))

	cases := []struct {
		name, path, body, fetchSite string
		want                        int
	}{
		{"delete without title", "/api/v1/notes/delete", `{}`, "", http.StatusBadRequest},
		{"edit without title", "/api/v1/notes/edit", `{"new_title":"b"}`, "", http.StatusBadRequest},
		{"edit without changes", "/api/v1/notes/edit", `{"title":"a"}`, "", http.StatusBadRequest},
		{"cross-site delete", "/api/v1/notes/delete", `{"title":"a"}`, "cross-site", http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			if tc.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			assert.Equal(t, tc.want, w.Code)
		})
	}
}
