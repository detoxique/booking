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
		"roomId":     roomID,
		"daysOfWeek": []int{1, 2, 3, 4, 5},
		"startTime":  "09:00",
		"endTime":    "17:00",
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

	time.Sleep(time.Second * 40)

	// 4. Получаем токен user
	userToken := getToken(t, "user")

	// 5. Получаем доступные слоты на завтра
	date := time.Now().Add(12 * time.Hour).Format("2006-01-02")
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
}
