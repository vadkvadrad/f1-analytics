package openf1

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const BaseURL = "https://api.openf1.org/v1"

type Client struct {
	httpClient *http.Client
}

// NewClient создает новый клиент OpenF1
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// request выполняет HTTP запрос к API
func (c *Client) request(endpoint string) ([]byte, error) {
	url := BaseURL + endpoint
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}

// GetSessions получает сессии по meeting_key
func (c *Client) GetSessions(meetingKey int, year int) ([]Session, error) {
	data, err := c.request(fmt.Sprintf("/sessions?meeting_key=%d&year=%d", meetingKey, year))
	if err != nil {
		return nil, err
	}

	var sessions []Session
	if err := json.Unmarshal(data, &sessions); err != nil {
		return nil, err
	}

	return sessions, nil
}

// GetLaps получает круги сессии
func (c *Client) GetLaps(sessionKey int) ([]Lap, error) {
	data, err := c.request(fmt.Sprintf("/laps?session_key=%d", sessionKey))
	if err != nil {
		return nil, err
	}

	var laps []Lap
	if err := json.Unmarshal(data, &laps); err != nil {
		return nil, err
	}

	return laps, nil
}

// GetPositions получает позиции в реальном времени
func (c *Client) GetPositions(sessionKey int) ([]Position, error) {
	data, err := c.request(fmt.Sprintf("/position?session_key=%d", sessionKey))
	if err != nil {
		return nil, err
	}

	var positions []Position
	if err := json.Unmarshal(data, &positions); err != nil {
		return nil, err
	}

	return positions, nil
}

// GetCarData получает телеметрию
func (c *Client) GetCarData(sessionKey int) ([]CarData, error) {
	data, err := c.request(fmt.Sprintf("/car_data?session_key=%d", sessionKey))
	if err != nil {
		return nil, err
	}

	var carData []CarData
	if err := json.Unmarshal(data, &carData); err != nil {
		return nil, err
	}

	return carData, nil
}

// GetLatestSession получает последнюю активную сессию
func (c *Client) GetLatestSession() ([]Session, error) {
	data, err := c.request("/sessions?session_key=latest")
	if err != nil {
		return nil, err
	}

	var sessions []Session
	if err := json.Unmarshal(data, &sessions); err != nil {
		return nil, err
	}

	return sessions, nil
}
