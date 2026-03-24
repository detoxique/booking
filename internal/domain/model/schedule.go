package model

type Schedule struct {
	ID         string `json:"id"`
	RoomId     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	DayOfWeek  int    `json:"dayOfWeek,omitempty"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}
