package openf1

import "time"

type Session struct {
	SessionKey   int       `json:"session_key"`
	MeetingKey   int       `json:"meeting_key"`
	SessionName  string    `json:"session_name"` // "Practice 1", "Qualifying", "Race", "Sprint", etc.
	DateStart    time.Time `json:"date_start"`
	DateEnd      time.Time `json:"date_end"`
	Year         int       `json:"year"`
	Location     string    `json:"location"`
	CountryName  string    `json:"country_name"`
	CountryCode  string    `json:"country_code"`
	CircuitKey   int       `json:"circuit_key"`
	CircuitShort string    `json:"circuit_short"`
}

type Lap struct {
	SessionKey      int       `json:"session_key"`
	DriverNumber    int       `json:"driver_number"`
	I1Speed         *float64  `json:"i1_speed"`
	I2Speed         *float64  `json:"i2_speed"`
	StSpeed         *float64  `json:"st_speed"`
	DateStart       time.Time `json:"date_start"`
	LapDuration     *float64  `json:"lap_duration"`
	SegmentsSector1 *float64  `json:"segments_sector_1"`
	SegmentsSector2 *float64  `json:"segments_sector_2"`
	SegmentsSector3 *float64  `json:"segments_sector_3"`
	LapNumber       int       `json:"lap_number"`
}

type Position struct {
	SessionKey   int       `json:"session_key"`
	DriverNumber int       `json:"driver_number"`
	Date         time.Time `json:"date"`
	Position     int       `json:"position"`
}

type CarData struct {
	SessionKey   int       `json:"session_key"`
	DriverNumber int       `json:"driver_number"`
	Date         time.Time `json:"date"`
	RPM          *int      `json:"rpm"`
	Speed        *int      `json:"speed"`
	Throttle     *float64  `json:"throttle"`
	Brake        *bool     `json:"brake"`
	DRS          *int      `json:"drs"`
}
