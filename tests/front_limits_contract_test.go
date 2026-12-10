package tests

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"pet-community/service"
	"pet-community/utils"
)

// frontLimitRe 匹配前端常量文件中的 `export const NAME = expr;`。
// 表达式仅含数字、空格与乘号（如 2 * 1024 * 1024），按此求值与后端常量比对。
var frontLimitRe = regexp.MustCompile(`(?m)^export const\s+([A-Z_]+)\s*=\s*([0-9\s*]+);`)

// parseFrontLimits 读取多个前端常量文件，返回 name → 数值。
func parseFrontLimits(t *testing.T, relPaths ...string) map[string]int64 {
	t.Helper()
	limits := make(map[string]int64)
	for _, rel := range relPaths {
		path := filepath.Join("..", "..", "front", "src", rel)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取前端限额文件失败 %s: %v", path, err)
		}
		for _, m := range frontLimitRe.FindAllStringSubmatch(string(raw), -1) {
			name, expr := m[1], m[2]
			var value int64 = 1
			for _, part := range strings.Split(expr, "*") {
				n, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
				if err != nil {
					t.Fatalf("解析 %s 表达式 %q 失败: %v", name, expr, err)
				}
				value *= n
			}
			limits[name] = value
		}
	}
	return limits
}

// TestFrontLimitsMatchBackend 锁住前后端重复常量：任一侧改动而另一侧未跟进即失败。
func TestFrontLimitsMatchBackend(t *testing.T) {
	limits := parseFrontLimits(t,
		"constants/limits.ts",
		"utils/topicPolicy.ts",
	)

	cases := []struct {
		name string
		want int64
	}{
		{"MAX_AVATAR_IMAGE_BYTES", utils.MaxAvatarBytes},
		{"MAX_POST_IMAGE_BYTES", utils.MaxPostImageBytes},
		{"MAX_VIDEO_BYTES", utils.MaxVideoBytes},
		{"MAX_VOICE_BYTES", utils.MaxVoiceBytes},
		{"MAX_VOICE_DURATION_SEC", int64(utils.VoiceDurationLimitSec)},
		{"MAX_ALBUM_VIDEO_DURATION_SEC", int64(utils.VideoDurationLimitSec)},
		{"MAX_MESSAGE_TEXT_RUNES", int64(service.MaxMessageContentRunes)},
		{"MESSAGE_RECALL_WINDOW_MS", service.MessageRecallWindow.Milliseconds()},
		{"MAX_SCHEDULE_DAYS", int64(service.MaxScheduleDays)},
		{"MAX_IMAGE_BATCH", 9},
		{"TOPIC_CREATE_MIN_LEVEL", int64(service.TopicCreateMinLevel)},
	}

	for _, tc := range cases {
		got, ok := limits[tc.name]
		if !ok {
			t.Errorf("前端缺少限额常量 %s", tc.name)
			continue
		}
		if got != tc.want {
			t.Errorf("%s 前后端不一致: front=%d backend=%d", tc.name, got, tc.want)
		}
	}

	// 单位换算自检：撤回窗口是毫秒，后端是 Duration。
	if want := (2 * time.Minute).Milliseconds(); service.MessageRecallWindow.Milliseconds() != want {
		t.Errorf("后端撤回窗口被改动，请同步前端: got=%d want=%d",
			service.MessageRecallWindow.Milliseconds(), want)
	}
}
