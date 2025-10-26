package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {

	handler := http.HandlerFunc(mainHandle)

	var testSity string

	for city := range cafeList {
		testSity = city
	}

	cafeInCity := len(cafeList[testSity])

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(cafeInCity, 100)},
	}
	for _, v := range requests {
		count := strconv.Itoa(v.count)
		url := "/cafe?city=" + testSity + "&count=" + count
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		body := response.Body.String()
		var gotCount int
		if body == "" {
			gotCount = 0
		} else {
			cafe := strings.Split(body, ",")
			gotCount = len(cafe)
		}

		assert.Equal(t, v.want, gotCount)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	searchCity := "moscow"
	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}
	for _, v := range requests {
		searchParams := v.search
		url := "/cafe?city=" + searchCity + "&search=" + searchParams
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		body := response.Body.String()
		var cafes []string
		if body != "" {
			cafes = strings.Split(body, ",")
		}
		assert.Len(t, cafes, v.wantCount)

		searchToLower := strings.ToLower(v.search)
		for _, cafe := range cafes {
			if !strings.Contains(strings.ToLower(cafe), searchToLower) {
				t.Errorf("search %s not found in %s", v.search, cafe)
			}
		}
	}

}
