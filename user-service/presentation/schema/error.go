package schema

type Error struct {
	Result  bool   `json:"result"`
	Message string `json:"message"`
}
