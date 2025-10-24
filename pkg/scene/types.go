package scene

type Scene struct {
	Description string `json:"description"`
	Content     string `json:"content"`
}

type SplitResult struct {
	Scenes []Scene `json:"scenes"`
}
