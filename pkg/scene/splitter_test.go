package scene

import (
	"encoding/json"
	"testing"
)

func TestSplitterBasic(t *testing.T) {
	splitter := NewSplitter()

	chapterText := `张三在家中醒来，阳光透过窗户洒在床上。他揉了揉眼睛，准备开始新的一天。

来到厨房，张三开始准备早餐。他打开冰箱，拿出鸡蛋和牛奶。

下午，张三来到公司。办公室里同事们正忙碌着。张三走到自己的座位，开始处理工作。

傍晚时分，张三完成了今天的工作。他收拾好东西，离开了办公室。`

	result := splitter.Split(chapterText)

	if len(result.Scenes) == 0 {
		t.Fatal("Expected scenes to be split, got 0 scenes")
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal result: %v", err)
	}

	t.Logf("Split result:\n%s", string(jsonData))
}

func TestSplitterEmpty(t *testing.T) {
	splitter := NewSplitter()
	result := splitter.Split("")

	if len(result.Scenes) != 0 {
		t.Errorf("Expected 0 scenes for empty input, got %d", len(result.Scenes))
	}
}

func TestSplitterSingleParagraph(t *testing.T) {
	splitter := NewSplitter()
	result := splitter.Split("这是一个简单的段落。")

	if len(result.Scenes) != 1 {
		t.Errorf("Expected 1 scene, got %d", len(result.Scenes))
	}
}

func TestLocationChange(t *testing.T) {
	splitter := NewSplitter()

	text := "张三在家里看书。"
	if !splitter.detectLocationChange(text) {
		t.Error("Expected to detect location change")
	}

	text = "他来到学校。"
	if !splitter.detectLocationChange(text) {
		t.Error("Expected to detect location change")
	}

	text = "他说了一句话。"
	if splitter.detectLocationChange(text) {
		t.Error("Should not detect location change")
	}
}

func TestTimeChange(t *testing.T) {
	splitter := NewSplitter()

	text := "清晨，阳光洒在大地上。"
	if !splitter.detectTimeChange(text) {
		t.Error("Expected to detect time change")
	}

	text = "第二天，他又来了。"
	if !splitter.detectTimeChange(text) {
		t.Error("Expected to detect time change")
	}

	text = "他说了一句话。"
	if splitter.detectTimeChange(text) {
		t.Error("Should not detect time change")
	}
}
