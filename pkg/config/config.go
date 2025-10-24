package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Novel     NovelConfig     `json:"novel"`
	Character CharacterConfig `json:"character"`
	Scene     SceneConfig     `json:"scene"`
	Audio     AudioConfig     `json:"audio"`
	Renderer  RendererConfig  `json:"renderer"`
}

type NovelConfig struct {
	InputPath string `json:"input_path"`
	Language  string `json:"language"`
}

type CharacterConfig struct {
	ModelPath string `json:"model_path"`
}

type SceneConfig struct {
	ImageWidth  int    `json:"image_width"`
	ImageHeight int    `json:"image_height"`
	Style       string `json:"style"`
}

type AudioConfig struct {
	SampleRate int    `json:"sample_rate"`
	Format     string `json:"format"`
}

type RendererConfig struct {
	FPS       int    `json:"fps"`
	OutputDir string `json:"output_dir"`
	Format    string `json:"format"`
}

func Load() (*Config, error) {
	return &Config{
		Novel: NovelConfig{
			Language: "zh",
		},
		Scene: SceneConfig{
			ImageWidth:  1920,
			ImageHeight: 1080,
			Style:       "anime",
		},
		Audio: AudioConfig{
			SampleRate: 44100,
			Format:     "mp3",
		},
		Renderer: RendererConfig{
			FPS:       24,
			OutputDir: "./output",
			Format:    "mp4",
		},
	}, nil
}

func LoadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Config) Save(path string) error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
