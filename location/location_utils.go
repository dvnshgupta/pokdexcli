package location

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func GetLocations(url string) (LocationResult, error) {
	res, err := http.Get(url)
	if err != nil {
		return LocationResult{}, fmt.Errorf("error creating request: %w", err)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationResult{}, fmt.Errorf("error reading response: %w", err)
	}

	var jsonData LocationResult
	if err := json.Unmarshal(data, &jsonData); err != nil {
		return LocationResult{}, fmt.Errorf("error unmarshalling data %w", err)
	}

	return jsonData, nil
}
