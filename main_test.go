package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHelloHandler(t *testing.T) {
    req := httptest.NewRequest("GET", "/", nil)
    rec := httptest.NewRecorder()

    helloHandler(rec, req)

    if rec.Code != http.StatusOK {
        t.Errorf("Expected status 200, got %d", rec.Code)
    }

    expected := "Hello from Jenkins CI/CD! Version 3\n"

    if rec.Body.String() != expected {
        t.Errorf("Expected %q, got %q", expected, rec.Body.String())
    }
}