package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/mingmingtsao/q-hackathon/pkg/scene"
)

func main() {
	chapterText := `清晨，阳光透过窗帘的缝隙洒进房间。张三慢慢睁开眼睛，新的一天开始了。

来到厨房，张三开始准备早餐。他打开冰箱，拿出鸡蛋和牛奶。"今天要做个好吃的早餐。"他自言自语道。

下午，张三来到公司。办公室里同事们正忙碌着。李四走过来说："张三，这个项目需要你帮忙看一下。"张三点点头，接过文件开始查看。

傍晚时分，张三完成了今天的工作。他收拾好东西，离开了办公室。街道上灯火通明，人来人往。

回到家中，张三打开电视，开始放松自己。这一天终于结束了。`

	splitter := scene.NewSplitter()
	result := splitter.Split(chapterText)

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatalf("转换JSON失败: %v", err)
	}

	fmt.Println("场景拆分结果:")
	fmt.Println(string(jsonData))
}
