package scene

type Generator struct {
	config GeneratorConfig
}

type GeneratorConfig struct {
	ImageWidth  int
	ImageHeight int
	Style       string
}

type Scene struct {
	ID          string
	Background  string
	Characters  []CharacterInScene
	Text        string
	AudioPath   string
}

type CharacterInScene struct {
	Name     string
	Position Position
	Pose     string
	Expression string
}

type Position struct {
	X float64
	Y float64
}

func NewGenerator(config GeneratorConfig) *Generator {
	return &Generator{
		config: config,
	}
}

func (g *Generator) Generate(description string, characters []string) (*Scene, error) {
	return nil, nil
}
