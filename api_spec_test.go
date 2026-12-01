package service_test

import (
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestAPISpecParses(t *testing.T) {
	data, err := os.ReadFile("api.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/bookings/{bookingId}/pay", "/bookings/{bookingId}/qr", "/access/verify",
		"/rooms/{roomId}/access-policy", "/rooms/{roomId}/access", "/rooms/{roomId}/access/{userId}",
	} {
		if _, ok := spec.Paths[path]; !ok {
			t.Errorf("missing API path %s", path)
		}
	}
}

func TestSaaSAPISpecParses(t *testing.T) {
	data, err := os.ReadFile("api-saas.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/api/coworkings", "/api/invitations/accept",
		"/api/coworkings/{coworkingId}/subscription/pay",
		"/api/coworkings/{coworkingId}/calendar",
		"/api/coworkings/{coworkingId}/rooms/list",
		"/api/coworkings/{coworkingId}/bookings/create",
		"/api/coworkings/{coworkingId}/access/verify",
	} {
		if _, ok := spec.Paths[path]; !ok {
			t.Errorf("missing SaaS API path %s", path)
		}
	}
}
