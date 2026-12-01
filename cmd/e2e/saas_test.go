package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func callAPI(t *testing.T, token, method, path string, body any) (*http.Response, map[string]any) {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		payload, _ := json.Marshal(body)
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, apiBase+"/api"+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "test-"+path)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp, data
}

func mustStatus(t *testing.T, resp *http.Response, data map[string]any, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Fatalf("got HTTP %d, want %d: %+v", resp.StatusCode, want, data)
	}
}

func registeredToken(t *testing.T, label string) string {
	t.Helper()
	email := fmt.Sprintf("%s-%d@example.com", label, time.Now().UnixNano())
	password := "secure-demo-password"
	resp, data := callAPI(t, "", "POST", "/auth/register", map[string]any{"email": email, "password": password, "role": "user"})
	mustStatus(t, resp, data, 201)
	resp, data = callAPI(t, "", "POST", "/auth/login", map[string]any{"email": email, "password": password})
	mustStatus(t, resp, data, 200)
	return data["token"].(string)
}

func TestSaaSIsolationInvitationsAndBilling(t *testing.T) {
	owner := registeredToken(t, "saas-owner")
	member := registeredToken(t, "saas-member")
	resp, data := callAPI(t, owner, "POST", "/coworkings", map[string]any{"name": "North Hub", "address": "Москва"})
	mustStatus(t, resp, data, 201)
	north := data["coworking"].(map[string]any)["id"].(string)
	resp, data = callAPI(t, owner, "POST", "/coworkings", map[string]any{"name": "South Hub", "address": "Казань"})
	mustStatus(t, resp, data, 201)
	south := data["coworking"].(map[string]any)["id"].(string)
	resp, data = callAPI(t, member, "GET", "/coworkings", nil)
	mustStatus(t, resp, data, 200)
	for _, item := range data["coworkings"].([]any) {
		id := item.(map[string]any)["id"].(string)
		if id == north || id == south {
			t.Fatal("uninvited coworking leaked into member list")
		}
	}
	resp, data = callAPI(t, member, "GET", fmt.Sprintf("/coworkings/%s/rooms/list", north), nil)
	mustStatus(t, resp, data, 403)
	resp, data = callAPI(t, owner, "POST", fmt.Sprintf("/coworkings/%s/invitations", north), map[string]any{"role": "member"})
	mustStatus(t, resp, data, 201)
	invite := data["token"].(string)
	resp, data = callAPI(t, member, "POST", "/invitations/accept", map[string]any{"token": invite})
	mustStatus(t, resp, data, 200)
	resp, data = callAPI(t, member, "GET", fmt.Sprintf("/coworkings/%s/rooms/list", north), nil)
	mustStatus(t, resp, data, 200)
	resp, data = callAPI(t, member, "GET", fmt.Sprintf("/coworkings/%s/rooms/list", south), nil)
	mustStatus(t, resp, data, 403)
	firstRoomID := ""
	for i := 0; i < 2; i++ {
		resp, data = callAPI(t, owner, "POST", fmt.Sprintf("/coworkings/%s/rooms/create", north), map[string]any{"name": fmt.Sprintf("Комната %d", i), "capacity": 6})
		mustStatus(t, resp, data, 201)
		if i == 0 {
			firstRoomID = data["room"].(map[string]any)["id"].(string)
		}
	}
	resp, data = callAPI(t, owner, "POST", fmt.Sprintf("/coworkings/%s/rooms/create", north), map[string]any{"name": "Лишняя комната", "capacity": 6})
	mustStatus(t, resp, data, 403)
	path := fmt.Sprintf("/coworkings/%s/subscription/pay", north)
	resp, data = callAPI(t, owner, "POST", path, map[string]any{"plan": "starter", "outcome": "success"})
	mustStatus(t, resp, data, 200)
	resp, data = callAPI(t, owner, "POST", fmt.Sprintf("/coworkings/%s/rooms/create", north), map[string]any{"name": "Новая комната", "capacity": 6})
	mustStatus(t, resp, data, 201)
	resp, data = callAPI(t, owner, "GET", fmt.Sprintf("/coworkings/%s/rooms/list", south), nil)
	mustStatus(t, resp, data, 200)
	if len(data["rooms"].([]any)) != 0 {
		t.Fatal("rooms leaked between coworkings")
	}
	resp, data = callAPI(t, owner, "PUT", fmt.Sprintf("/coworkings/%s/rooms/%s/price", north, firstRoomID), map[string]any{"priceKopecks": 120000})
	mustStatus(t, resp, data, 200)
	resp, data = callAPI(t, owner, "POST", fmt.Sprintf("/coworkings/%s/rooms/%s/schedule/create", north, firstRoomID), map[string]any{
		"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7}, "startTime": "09:00", "endTime": "17:00",
	})
	mustStatus(t, resp, data, 201)
	date := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
	resp, data = callAPI(t, member, "GET", fmt.Sprintf("/coworkings/%s/rooms/%s/slots/list?date=%s", north, firstRoomID, date), nil)
	mustStatus(t, resp, data, 200)
	slots := data["slots"].([]any)
	if len(slots) == 0 {
		t.Fatal("expected slots in member coworking")
	}
	slotID := slots[0].(map[string]any)["id"].(string)
	resp, data = callAPI(t, member, "POST", fmt.Sprintf("/coworkings/%s/bookings/create", north), map[string]any{"slotId": slotID})
	mustStatus(t, resp, data, 201)
	bookingID := data["booking"].(map[string]any)["id"].(string)
	resp, data = callAPI(t, owner, "PUT", fmt.Sprintf("/coworkings/%s/rooms/%s/price", north, firstRoomID), map[string]any{"priceKopecks": 140000})
	mustStatus(t, resp, data, 200)
	resp, data = callAPI(t, member, "POST", fmt.Sprintf("/coworkings/%s/bookings/%s/pay", north, bookingID), map[string]any{"outcome": "success"})
	mustStatus(t, resp, data, 200)
	if amount := data["payment"].(map[string]any)["amountKopecks"].(float64); amount != 120000 {
		t.Fatalf("booking price changed after reservation: %v", amount)
	}
	resp, data = callAPI(t, member, "POST", fmt.Sprintf("/coworkings/%s/bookings/%s/qr", north, bookingID), nil)
	mustStatus(t, resp, data, 200)
	qr := data["qrPayload"].(string)
	resp, data = callAPI(t, owner, "GET", fmt.Sprintf("/coworkings/%s/calendar?date=%s", north, date), nil)
	mustStatus(t, resp, data, 200)
	foundBooked := false
	for _, raw := range data["slots"].([]any) {
		item := raw.(map[string]any)
		if item["id"] == slotID && item["status"] == "booked" {
			foundBooked = true
		}
	}
	if !foundBooked {
		t.Fatal("calendar did not mark paid booking as occupied")
	}
	resp, data = callAPI(t, owner, "POST", fmt.Sprintf("/coworkings/%s/access/verify", north), map[string]any{"qrPayload": qr})
	mustStatus(t, resp, data, 403)
	resp, data = callAPI(t, owner, "POST", fmt.Sprintf("/coworkings/%s/access/verify", north), map[string]any{"qrPayload": qr, "simulateArrival": true})
	mustStatus(t, resp, data, 200)
	if data["allowed"] != true || data["simulated"] != true {
		t.Fatalf("expected simulated access: %+v", data)
	}
	resp, data = callAPI(t, owner, "POST", fmt.Sprintf("/coworkings/%s/access/verify", south), map[string]any{"qrPayload": qr})
	mustStatus(t, resp, data, 404)
}

func TestSaaSRegisteredOwnerOnboarding(t *testing.T) {
	token := registeredToken(t, "onboarding-owner")
	var resp *http.Response
	var data map[string]any
	resp, data = callAPI(t, token, "POST", "/coworkings", map[string]any{"name": "Owner Studio", "address": "Москва"})
	mustStatus(t, resp, data, 201)
	id := data["coworking"].(map[string]any)["id"].(string)
	resp, data = callAPI(t, token, "GET", fmt.Sprintf("/coworkings/%s/dashboard", id), nil)
	mustStatus(t, resp, data, 200)
}
