package memory

import (
	"fmt"
	"time"

	"github.com/xiaoxin/babycode/internal/types"
)

type StalenessChecker struct {
	thresholdDays int
}

func NewStalenessChecker(thresholdDays int) *StalenessChecker {
	return &StalenessChecker{thresholdDays: thresholdDays}
}

func (s *StalenessChecker) Check(entry types.MemoryEntry) (bool, string) {
	ageDays := int(time.Since(entry.ModifiedAt).Hours() / 24)

	if ageDays > s.thresholdDays {
		warning := fmt.Sprintf("此记录已存储 %d 天，信息可能已过时，使用前请验证", ageDays)
		return true, warning
	}

	if ageDays > 0 {
		warning := fmt.Sprintf("此记录已存储 %d 天", ageDays)
		return false, warning
	}

	return false, ""
}
