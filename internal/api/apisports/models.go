package apisports

// API Response structures

type SeasonsResponse struct {
	Get        string      `json:"get"`
	Parameters interface{} `json:"parameters"` // Может быть массивом или объектом
	Errors     interface{} `json:"errors"`     // Может быть массивом или объектом
	Results    int         `json:"results"`
	Response   []int       `json:"response"`
}

type RacesResponse struct {
	Get        string      `json:"get"`
	Parameters interface{} `json:"parameters"` // Может быть массивом или объектом
	Errors     interface{} `json:"errors"`     // Может быть массивом или объектом
	Results    int         `json:"results"`
	Response   []Race      `json:"response"`
}

type Race struct {
	ID          int `json:"id"`
	Competition struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Location struct {
			Country string `json:"country"`
			City    string `json:"city"`
		} `json:"location"`
	} `json:"competition"`
	Circuit struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Image string `json:"image"`
	} `json:"circuit"`
	Season int    `json:"season"`
	Type   string `json:"type"` // "Race", "Sprint", "1st Qualifying", "2nd Qualifying", "3rd Qualifying", "Sprint Shootout"
	Laps   struct {
		Current *int `json:"current"`
		Total   *int `json:"total"`
	} `json:"laps"`
	Distance string `json:"distance"`
	Timezone string `json:"timezone"`
	Date     string `json:"date"` // ISO 8601 format
	Weather  *struct {
		WindSpeed *string `json:"wind_speed"`
		Humidity  *string `json:"humidity"`
		Pressure  *string `json:"pressure"`
		Temp      *string `json:"temp"`
	} `json:"weather"`
	Status interface{} `json:"status"` // Может быть строкой или объектом {long, short}
}

type CircuitsResponse struct {
	Get        string      `json:"get"`
	Parameters interface{} `json:"parameters"` // Может быть массивом или объектом
	Errors     interface{} `json:"errors"`     // Может быть массивом или объектом
	Results    int         `json:"results"`
	Response   []Circuit   `json:"response"`
}

type Circuit struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	Competition struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Location struct {
			Country string `json:"country"`
			City    string `json:"city"`
		} `json:"location"`
	} `json:"competition"`
	Country string `json:"country"`
	City    string `json:"city"`
}

type DriversResponse struct {
	Get        string      `json:"get"`
	Parameters interface{} `json:"parameters"` // Может быть массивом или объектом
	Errors     interface{} `json:"errors"`     // Может быть массивом или объектом
	Results    int         `json:"results"`
	Response   []Driver    `json:"response"`
}

type Driver struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Abbr        string `json:"abbr"`
	Image       string `json:"image"`
	Nationality string `json:"nationality"`
	Country     struct {
		Name string `json:"name"`
		Code string `json:"code"`
	} `json:"country"`
	Birthdate *string `json:"birthdate"`
	Number    *int    `json:"number"`
	Teams     []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"teams"`
}

type TeamsResponse struct {
	Get        string      `json:"get"`
	Parameters interface{} `json:"parameters"` // Может быть массивом или объектом
	Errors     interface{} `json:"errors"`     // Может быть массивом или объектом
	Results    int         `json:"results"`
	Response   []Team      `json:"response"`
}

type Team struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Logo          string `json:"logo"`
	Base          string `json:"base"`
	FirstEntry    int    `json:"first_entry"`
	Championships int    `json:"championships"`
	Country       struct {
		Name string `json:"name"`
		Code string `json:"code"`
	} `json:"country"`
}

type RaceResultsResponse struct {
	Get        string                 `json:"get"`
	Parameters map[string]interface{} `json:"parameters"`
	Errors     interface{}            `json:"errors"`
	Results    int                    `json:"results"`
	Response   []RaceResult           `json:"response"`
}

type RaceResult struct {
	Position int `json:"position"`
	Driver   struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"driver"`
	Team struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"team"`
	Time       *string `json:"time"`
	Points     int     `json:"points"`
	FastestLap *struct {
		Rank int    `json:"rank"`
		Time string `json:"time"`
	} `json:"fastest_lap"`
	Grid   int    `json:"grid"`
	Laps   int    `json:"laps"`
	Status string `json:"status"` // "Finished", "+1 Lap", "DNF", etc.
}

type QualifyingResultsResponse struct {
	Get        string             `json:"get"`
	Parameters interface{}        `json:"parameters"` // Может быть массивом или объектом
	Errors     interface{}        `json:"errors"`
	Results    int                `json:"results"`
	Response   []QualifyingResult `json:"response"`
}

type QualifyingResult struct {
	Position int `json:"position"`
	Driver   struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"driver"`
	Team struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"team"`
	Q1 *string `json:"q1"`
	Q2 *string `json:"q2"`
	Q3 *string `json:"q3"`
}

type DriverStandingsResponse struct {
	Get        string           `json:"get"`
	Parameters interface{}      `json:"parameters"` // Может быть массивом или объектом
	Errors     interface{}      `json:"errors"`
	Results    int              `json:"results"`
	Response   []DriverStanding `json:"response"`
}

type DriverStanding struct {
	Position int `json:"position"`
	Driver   struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"driver"`
	Team struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"team"`
	Points float64 `json:"points"`
	Wins   int     `json:"wins"`
}

type ConstructorStandingsResponse struct {
	Get        string                `json:"get"`
	Parameters interface{}           `json:"parameters"` // Может быть массивом или объектом
	Errors     interface{}           `json:"errors"`
	Results    int                   `json:"results"`
	Response   []ConstructorStanding `json:"response"`
}

type ConstructorStanding struct {
	Position int `json:"position"`
	Team     struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"team"`
	Points float64 `json:"points"`
	Wins   int     `json:"wins"`
}
