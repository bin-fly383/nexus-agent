// 内置工具：统计文本字符数、行数、词数
package tool

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
)

// RegisterSimple 注册 calculator 与 datetime。
func RegisterTextStats(r Registry) {
	r.Register("textstats", runTextStats)
}

func runTextStats(_ context.Context, args map[string]any, _ string) (string, error) {
	text, _ := args["text"].(string)
	if text == "" {
		return "", fmt.Errorf("text is required")
	}
	stats := map[string]int{
		"chars": utf8.RuneCountInString(text),
		"words": len(strings.Fields(text)),
		"lines": strings.Count(text, "\n") + 1,
	}
	return fmt.Sprintf("Characters: %d, Words: %d, Lines: %d", stats["chars"], stats["words"], stats["lines"]), nil
}
