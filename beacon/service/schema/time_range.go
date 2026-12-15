package schema

import (
	"fmt"

	apperrors "beacon/pkg/errors"
)

// MaxUsageWindowSeconds 限制单次趋势查询的最大时间窗口。
// 监控时间序列默认保留 7 天（Retention.Days），窗口超过保留期只会
// 放大查询与响应体积，不能带来更多数据。
const MaxUsageWindowSeconds int64 = 7 * 24 * 60 * 60

// ValidateUsageRange 校验趋势查询的 start_time/end_time。
// 0 起点保留历史 epoch 语义；倒序、负值与超过保留窗口均拒绝。
func ValidateUsageRange(start, end int64) error {
	if start == 0 && end == 0 {
		return nil
	}
	if start < 0 || end < 0 {
		return apperrors.New400Error("start_time and end_time must not be negative")
	}
	if end <= start {
		return apperrors.New400Error("end_time must be greater than start_time")
	}
	if end-start > MaxUsageWindowSeconds {
		return apperrors.New400Error(fmt.Sprintf("time range exceeds %d seconds", MaxUsageWindowSeconds))
	}
	return nil
}
