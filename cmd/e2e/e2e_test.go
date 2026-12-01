package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

const apiBase = "http://localhost:8080"

type TokenResponse struct {
	Token string `json:"token"`
}

type Room struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Schedule struct {
	ID         string `json:"id"`
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type Slot struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

type Booking struct {
	ID     string `json:"id"`
	SlotID string `json:"slotId"`
	UserID string `json:"userId"`
	Status string `json:"status"`
}

func getToken(t *testing.T, role string) string {
	t.Helper()
	payload := map[string]string{"role": role}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(apiBase+"/dummyLogin", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("failed to get token: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		t.Fatalf("failed to decode token: %v", err)
	}
	return tokenResp.Token
}

func TestE2E_CreateRoomScheduleBooking(t *testing.T) {
	// 1. Получаем токен admin
	adminToken := getToken(t, "admin")

	// 2. Создаём переговорку
	roomPayload := map[string]interface{}{
		"name":     "Test Room",
		"capacity": 10,
	}
	roomBody, _ := json.Marshal(roomPayload)
	req, _ := http.NewRequest("POST", apiBase+"/rooms/create", bytes.NewReader(roomBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to create room: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	var roomResp struct {
		Room Room `json:"room"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&roomResp); err != nil {
		t.Fatalf("failed to decode room: %v", err)
	}

	roomID := roomResp.Room.ID
	t.Logf("room id %s", roomID)

	// 3. Создаём расписание
	schedulePayload := map[string]interface{}{
		"roomId": roomID, "daysOfWeek": []int{1, 2, 3, 4, 5},
		"startTime": "09:00", "endTime": "17:00",
	}
	scheduleBody, _ := json.Marshal(schedulePayload)
	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/rooms/%s/schedule/create", apiBase, roomID), bytes.NewReader(scheduleBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to create schedule: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 for schedule, got %d", resp.StatusCode)
	}

	// 4. Получаем токен user
	userToken := getToken(t, "user")

	// 5. Получаем доступные слоты на завтра
	day := time.Now().UTC().AddDate(0, 0, 1)
	for day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
		day = day.AddDate(0, 0, 1)
	}
	date := day.Format("2006-01-02")
	req, _ = http.NewRequest("GET", fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", apiBase, roomID, date), nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to get slots: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for slots, got %d", resp.StatusCode)
	}

	var slotsResp struct {
		Slots []Slot `json:"slots"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&slotsResp); err != nil {
		t.Fatalf("failed to decode slots: %v", err)
	}
	if len(slotsResp.Slots) == 0 {
		t.Fatalf("expected at least one slot")
	}

	slotID := slotsResp.Slots[0].ID
	policyBody := bytes.NewBufferString(`{"restricted":true}`)
	req, _ = http.NewRequest("PUT", fmt.Sprintf("%s/rooms/%s/access-policy", apiBase, roomID), policyBody)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to restrict room: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for policy, got %d", resp.StatusCode)
	}

	// 6. Создаём бронь
	bookingPayload := map[string]interface{}{
		"slotId":               slotID,
		"createConferenceLink": true,
	}
	bookingBody, _ := json.Marshal(bookingPayload)
	req, _ = http.NewRequest("POST", apiBase+"/bookings/create", bytes.NewReader(bookingBody))
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to create booking: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 before room grant, got %d", resp.StatusCode)
	}
	resp.Body.Close()
	req, _ = http.NewRequest("PUT", fmt.Sprintf("%s/rooms/%s/access/%s", apiBase, roomID, "6fadfe4a-1cd6-42c8-9069-d7f7596df4db"), nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to grant room: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for grant, got %d", resp.StatusCode)
	}
	req, _ = http.NewRequest("POST", apiBase+"/bookings/create", bytes.NewReader(bookingBody))
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to create granted booking: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 for booking, got %d", resp.StatusCode)
	}

	var bookingResp struct {
		Booking Booking `json:"booking"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&bookingResp); err != nil {
		t.Fatalf("failed to decode booking: %v", err)
	}

	t.Logf("Booking created successfully: %+v", bookingResp.Booking)
	if bookingResp.Booking.Status != "pending_payment" {
		t.Fatalf("expected payment hold, got %s", bookingResp.Booking.Status)
	}
	payBody := bytes.NewBufferString(`{"outcome":"success"}`)
	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/bookings/%s/pay", apiBase, bookingResp.Booking.ID), payBody)
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Idempotency-Key", bookingResp.Booking.ID)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to pay: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for payment, got %d", resp.StatusCode)
	}
	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/bookings/%s/qr", apiBase, bookingResp.Booking.ID), nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to issue QR: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for QR, got %d", resp.StatusCode)
	}
	var qrResp struct {
		QRPayload string `json:"qrPayload"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&qrResp); err != nil {
		t.Fatalf("decode QR: %v", err)
	}
	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/bookings/%s/cancel", apiBase, bookingResp.Booking.ID), nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to cancel: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for cancellation, got %d", resp.StatusCode)
	}
	verifyBody, _ := json.Marshal(qrResp)
	req, _ = http.NewRequest("POST", apiBase+"/access/verify", bytes.NewReader(verifyBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to verify revoked QR: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected revoked QR to return 404, got %d", resp.StatusCode)
	}
	req, _ = http.NewRequest("POST", apiBase+"/bookings/create", bytes.NewReader(bookingBody))
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to rebook cancelled slot: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 after cancellation, got %d", resp.StatusCode)
	}
	var second struct {
		Booking Booking `json:"booking"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&second); err != nil {
		t.Fatalf("decode second booking: %v", err)
	}
	req, _ = http.NewRequest("POST", fmt.Sprintf("%s/bookings/%s/pay", apiBase, second.Booking.ID), bytes.NewBufferString(`{"outcome":"fail"}`))
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Idempotency-Key", second.Booking.ID)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed mock decline: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for declined payment, got %d", resp.StatusCode)
	}
	req, _ = http.NewRequest("POST", apiBase+"/bookings/create", bytes.NewReader(bookingBody))
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to rebook declined slot: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 after declined payment, got %d", resp.StatusCode)
	}
}
