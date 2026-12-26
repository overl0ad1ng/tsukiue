package format

import (
	"fmt"
	"time"
)

const (
	secondsPerMinute = 60
	secondsPerHour   = 60 * secondsPerMinute
	secondsPerDay    = 24 * secondsPerHour
)

// Uptime 将运行时长格式化为紧凑易读的字符串，按量级保留最多两个相邻时间单位：
//   - 小于 1 分钟：32s
//   - 小于 1 小时：32m 15s（整分时省略秒，如 5m）
//   - 小于 1 天：5h 32m（整小时时省略分，如 2h）
//   - 1 天及以上：3d 12h（整天时省略小时，如 3d）
//
// 负数或不足 1 秒的时长会向下截断为 "0s"。
func Uptime(d time.Duration) string {
	if d <= 0 {
		return "0s"
	}

	totalSeconds := int64(d / time.Second)
	if totalSeconds < secondsPerMinute {
		return fmt.Sprintf("%ds", totalSeconds)
	}

	if totalSeconds < secondsPerHour {
		minutes := totalSeconds / secondsPerMinute
		seconds := totalSeconds % secondsPerMinute
		if seconds == 0 {
			return fmt.Sprintf("%dm", minutes)
		}

		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}

	if totalSeconds < secondsPerDay {
		hours := totalSeconds / secondsPerHour
		minutes := (totalSeconds % secondsPerHour) / secondsPerMinute
		if minutes == 0 {
			return fmt.Sprintf("%dh", hours)
		}

		return fmt.Sprintf("%dh %dm", hours, minutes)
	}

	days := totalSeconds / secondsPerDay
	hours := (totalSeconds % secondsPerDay) / secondsPerHour
	if hours == 0 {
		return fmt.Sprintf("%dd", days)
	}

	return fmt.Sprintf("%dd %dh", days, hours)
}
