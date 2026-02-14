package apisports

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

const BaseURL = "https://v1.formula-1.api-sports.io"

type Client struct {
	apiKey     string
	httpClient *http.Client
}

// NewClient создает новый клиент API-Sports
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// request выполняет HTTP запрос к API
func (c *Client) request(endpoint string) ([]byte, error) {
	url := BaseURL + endpoint
	
	// Проверяем наличие API ключа
	if c.apiKey == "" {
		return nil, fmt.Errorf("API ключ не установлен")
	}
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// Устанавливаем заголовки для API-Sports
	req.Header.Set("x-rapidapi-key", c.apiKey)
	req.Header.Set("x-rapidapi-host", "v1.formula-1.api-sports.io")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ошибка HTTP запроса: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		// Логируем ошибку для отладки
		errorMsg := string(body)
		if len(errorMsg) > 500 {
			errorMsg = errorMsg[:500] + "..."
		}
		return nil, fmt.Errorf("API error: %d - %s (URL: %s)", resp.StatusCode, errorMsg, url)
	}

	// Логируем ответ для отладки (первые 500 символов)
	if len(body) > 0 {
		preview := string(body)
		if len(preview) > 500 {
			preview = preview[:500] + "..."
		}
		log.Printf("API Response (%s): %s", endpoint, preview)
	} else {
		log.Printf("API Response (%s): пустой ответ", endpoint)
	}

	return body, nil
}

// GetSeasons получает список сезонов
func (c *Client) GetSeasons() (*SeasonsResponse, error) {
	data, err := c.request("/seasons")
	if err != nil {
		return nil, err
	}

	var response SeasonsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetRaces получает гонки сезона
func (c *Client) GetRaces(season int) (*RacesResponse, error) {
	data, err := c.request(fmt.Sprintf("/races?season=%d", season))
	if err != nil {
		return nil, err
	}

	var response RacesResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetCircuits получает список трасс
func (c *Client) GetCircuits() (*CircuitsResponse, error) {
	data, err := c.request("/circuits")
	if err != nil {
		return nil, err
	}

	var response CircuitsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetDrivers получает пилотов (без параметра season, так как API не поддерживает его)
func (c *Client) GetDrivers(season int) (*DriversResponse, error) {
	// API-Sports не поддерживает параметр season для /drivers
	endpoint := "/drivers"
	log.Printf("Запрос к API: %s", endpoint)
	
	data, err := c.request(endpoint)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса пилотов: %w", err)
	}

	var response DriversResponse
	if err := json.Unmarshal(data, &response); err != nil {
		log.Printf("Ошибка парсинга JSON для пилотов: %v, данные: %s", err, string(data[:min(200, len(data))]))
		return nil, fmt.Errorf("ошибка парсинга JSON: %w", err)
	}

	if response.Errors != nil {
		log.Printf("API вернул ошибки: %v", response.Errors)
	}

	return &response, nil
}

// GetTeams получает команды (без параметра season, так как API не поддерживает его)
func (c *Client) GetTeams(season int) (*TeamsResponse, error) {
	// API-Sports не поддерживает параметр season для /teams
	// Используем endpoint без параметра
	endpoint := "/teams"
	log.Printf("Запрос к API: %s", endpoint)
	
	data, err := c.request(endpoint)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса команд: %w", err)
	}

	var response TeamsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		log.Printf("Ошибка парсинга JSON для команд: %v, данные: %s", err, string(data[:min(200, len(data))]))
		return nil, fmt.Errorf("ошибка парсинга JSON: %w", err)
	}

	if response.Errors != nil {
		log.Printf("API вернул ошибки: %v", response.Errors)
	}

	return &response, nil
}

// GetRaceResults получает результаты гонки
func (c *Client) GetRaceResults(raceID int) (*RaceResultsResponse, error) {
	data, err := c.request(fmt.Sprintf("/rankings/races?race=%d", raceID))
	if err != nil {
		return nil, err
	}

	var response RaceResultsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetQualifyingResults получает результаты квалификации
func (c *Client) GetQualifyingResults(raceID int) (*QualifyingResultsResponse, error) {
	data, err := c.request(fmt.Sprintf("/qualifying?race=%d", raceID))
	if err != nil {
		return nil, err
	}

	var response QualifyingResultsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetDriverStandings получает стендинги пилотов
func (c *Client) GetDriverStandings(season int) (*DriverStandingsResponse, error) {
	data, err := c.request(fmt.Sprintf("/rankings/drivers?season=%d", season))
	if err != nil {
		return nil, err
	}

	var response DriverStandingsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetConstructorStandings получает стендинги команд
func (c *Client) GetConstructorStandings(season int) (*ConstructorStandingsResponse, error) {
	data, err := c.request(fmt.Sprintf("/rankings/teams?season=%d", season))
	if err != nil {
		return nil, err
	}

	var response ConstructorStandingsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	return &response, nil
}
