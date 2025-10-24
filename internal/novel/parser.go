package novel

type Parser struct {
	config ParserConfig
}

type ParserConfig struct {
	Language string
}

func NewParser() *Parser {
	return &Parser{
		config: ParserConfig{
			Language: "zh",
		},
	}
}

func (p *Parser) Parse(content string) (*Novel, error) {
	return nil, nil
}

type Novel struct {
	Title      string
	Chapters   []Chapter
	Characters []Character
}

type Chapter struct {
	Number  int
	Title   string
	Content string
	Scenes  []Scene
}

type Scene struct {
	Description string
	Characters  []string
	Dialogue    []Dialogue
	Location    string
}

type Dialogue struct {
	Character string
	Text      string
}

type Character struct {
	Name        string
	Description string
	Traits      []string
}
