package renderer

type VideoRenderer struct {
	config RendererConfig
}

type RendererConfig struct {
	FPS        int
	OutputDir  string
	Format     string
}

type VideoScene struct {
	ImagePath string
	AudioPath string
	Duration  float64
	Text      string
}

func NewVideoRenderer(config RendererConfig) *VideoRenderer {
	return &VideoRenderer{
		config: config,
	}
}

func (r *VideoRenderer) RenderScene(scene *VideoScene) (string, error) {
	return "", nil
}

func (r *VideoRenderer) CombineScenes(scenePaths []string) (string, error) {
	return "", nil
}
