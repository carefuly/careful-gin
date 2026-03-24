/**
 * Description：
 * FileName：format.go
 * Author：CJiaの用心
 * Create：2026/3/18 23:36:23
 * Remark：
 */

package format

import (
	"encoding/json"
	"fmt"
	"go.uber.org/zap"
)

// PrintFormattedJSON 将任意数据格式化为 JSON 并打印
// data: 要格式化输出的任意数据（结构体、切片、map 等）
// indent: 可选参数，自定义缩进字符串（默认使用两个空格）
func PrintFormattedJSON(data any, indent ...string) {
	// 处理可选缩进参数：如果传入了 indent，使用第一个值；否则用两个空格
	prefix := ""
	indentStr := "  "
	if len(indent) > 0 && indent[0] != "" {
		indentStr = indent[0]
	}

	// 将数据序列化为带缩进的 JSON 字节切片
	jsonBytes, err := json.MarshalIndent(data, prefix, indentStr)
	if err != nil {
		zap.L().Error("JSON 序列化失败",
			zap.Error(err),
			zap.Any("raw_data", data),
		)
		return
	}

	// 打印格式化后的 JSON（转成字符串并换行，保证输出美观）
	fmt.Println(string(jsonBytes))
}
