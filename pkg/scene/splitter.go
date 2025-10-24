package scene

import (
	"regexp"
	"strings"
)

type Splitter struct {
	locationPatterns []string
	timePatterns     []string
}

func NewSplitter() *Splitter {
	return &Splitter{
		locationPatterns: []string{
			`在.*?[,，。]`,
			`来到.*?[,，。]`,
			`走进.*?[,，。]`,
			`回到.*?[,，。]`,
			`进入.*?[,，。]`,
			`到达.*?[,，。]`,
			`前往.*?[,，。]`,
		},
		timePatterns: []string{
			`(清晨|早上|上午|中午|下午|傍晚|晚上|深夜|午夜)`,
			`(第二天|次日|翌日|隔天)`,
			`(过了.*?[,，。])`,
			`(.*?之后[,，。])`,
			`(.*?小时后[,，。])`,
			`(.*?天后[,，。])`,
		},
	}
}

func (s *Splitter) Split(chapterText string) *SplitResult {
	if strings.TrimSpace(chapterText) == "" {
		return &SplitResult{Scenes: []Scene{}}
	}

	paragraphs := s.splitIntoParagraphs(chapterText)
	if len(paragraphs) == 0 {
		return &SplitResult{Scenes: []Scene{}}
	}

	scenes := []Scene{}
	currentScene := []string{}
	lastChangeType := ""

	for i, para := range paragraphs {
		hasLocationChange := s.detectLocationChange(para)
		hasTimeChange := s.detectTimeChange(para)

		if (hasLocationChange || hasTimeChange) && len(currentScene) > 0 {
			description := s.generateSceneDescription(currentScene, lastChangeType)
			scenes = append(scenes, Scene{
				Description: description,
				Content:     strings.Join(currentScene, "\n\n"),
			})
			currentScene = []string{para}

			if hasLocationChange {
				lastChangeType = "location"
			} else if hasTimeChange {
				lastChangeType = "time"
			}
		} else {
			currentScene = append(currentScene, para)
			if i == 0 {
				lastChangeType = "initial"
			}
		}
	}

	if len(currentScene) > 0 {
		description := s.generateSceneDescription(currentScene, lastChangeType)
		scenes = append(scenes, Scene{
			Description: description,
			Content:     strings.Join(currentScene, "\n\n"),
		})
	}

	return &SplitResult{Scenes: scenes}
}

func (s *Splitter) splitIntoParagraphs(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	paragraphs := []string{}
	for _, p := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			paragraphs = append(paragraphs, trimmed)
		}
	}

	return paragraphs
}

func (s *Splitter) detectLocationChange(text string) bool {
	for _, pattern := range s.locationPatterns {
		matched, _ := regexp.MatchString(pattern, text)
		if matched {
			return true
		}
	}
	return false
}

func (s *Splitter) detectTimeChange(text string) bool {
	for _, pattern := range s.timePatterns {
		matched, _ := regexp.MatchString(pattern, text)
		if matched {
			return true
		}
	}
	return false
}

func (s *Splitter) generateSceneDescription(paragraphs []string, changeType string) string {
	if len(paragraphs) == 0 {
		return "未知场景"
	}

	firstPara := paragraphs[0]
	if len(firstPara) > 50 {
		firstPara = firstPara[:50] + "..."
	}

	switch changeType {
	case "location":
		return "地点变化: " + firstPara
	case "time":
		return "时间变化: " + firstPara
	case "initial":
		return "开场场景: " + firstPara
	default:
		return "场景: " + firstPara
	}
}
