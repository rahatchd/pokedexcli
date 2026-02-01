package pokeapi

const (
	BaseUrl = "https://pokeapi.co/api/v2/"
)

type NamedResource struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}
