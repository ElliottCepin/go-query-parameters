package main

import (
	"net/http/httptest"
	"testing"
)

// serveConvert
func TestConvertCelsius(t *testing.T) {
	req := httptest.NewRequest("GET", "/convert?fahrenheit=0", nil)
	rec := httptest.NewRecorder()

	serveConvert(rec, req)
	
	if (rec.Body.String() != "32.0") {
		t.Errorf("Got %q, expected %q", rec.Body.String(), "32.0")
	}

}

func TestConvertFahrenheit(t *testing.T) {
	req := httptest.NewRequest("GET", "/convert?celsius=32", nil)
	rec := httptest.NewRecorder()

	serveConvert(rec, req)
	
	if (rec.Body.String() != "0.0") {
		t.Errorf("Got %q, expected %q", rec.Body.String(), "0.0")
	}

}
