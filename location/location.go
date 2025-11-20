package location

type Location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type LocationResult struct {
	Count    int        `json:"count"`
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []Location `json:"results"`
}

var CurrentLocations = LocationResult{
	Next: "https://pokeapi.co/api/v2/location-area",
}
