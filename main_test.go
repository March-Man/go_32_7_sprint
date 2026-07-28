package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCafeNegative проверяет некорректные запросы к серверу кафе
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

// TestCafeWhenOk проверяет корректные запросы к серверу кафе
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

// TestCafeCount проверяет работу сервера при разных значениях параметра count
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: 100},
	}
	for _, req := range requests {
		url := fmt.Sprintf("/cafe?count=%d&city=moscow", req.count)

		response := httptest.NewRecorder()
		request := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, request)

		require.Equal(t, http.StatusOK, response.Code, "запрос с count=%d должен возвращать статус 200", req.count)
		body := strings.TrimSpace(response.Body.String())
		if req.want == 0 {
			assert.Empty(t, body, "при count=0 ответ должен быть пустым")
			continue
		}
		cafes := strings.Split(body, ",")
		totalCafes := len(cafeList["moscow"])
		expected := req.want
		if req.want > totalCafes {
			expected = totalCafes
		}
		assert.Len(t, cafes, expected, "при count=%d должно вернуться %d кафе", req.count, expected)
	}
}

// TestCafeSearch проверяет результат поиска кафе по указанной подстроке
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}
	for _, req := range requests {
		url := fmt.Sprintf("/cafe?search=%s&city=moscow", req.search)
		response := httptest.NewRecorder()
		request := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code, "запрос с search=%q должен возвращать статус 200", req.search)
		body := strings.TrimSpace(response.Body.String())
		if req.wantCount == 0 {
			assert.Empty(t, body, "при search=%q ответ должен быть пустым", req.search)
			continue
		}
		cafes := strings.Split(body, ",")
		assert.Len(t, cafes, req.wantCount, "при search=%q должно вернуться %d кафе", req.search, req.wantCount)
		searchUpper := strings.ToUpper(req.search)
		for _, cafe := range cafes {
			cafeUpper := strings.ToUpper(cafe)
			assert.True(t, strings.Contains(cafeUpper, searchUpper), "кафе %q должно содержать подстроку %q", cafe, req.search)
		}
	}
}

//Знаю что комменты лучше делать на английском, но я сейчас далеко от цивилизации и
// интернет тут оставляет желать лучшего. В следующих итоговых заданиях учту))
