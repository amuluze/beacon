package task

import (
	"errors"
	"testing"

	"collia/pkg/psutil"
)

// 采集失败时不得返回零值快照：零值带真实时间戳，服务端无法与「真的为 0」
// 区分，趋势线会掉到 0 再弹回。返回 nil 才能让上层跳过该采样点。
func TestNetConnTaskReturnsNilOnCollectionError(t *testing.T) {
	original := collectTCPConnections
	t.Cleanup(func() { collectTCPConnections = original })
	collectTCPConnections = func() (psutil.TCPConnStat, error) {
		return psutil.TCPConnStat{}, errors.New("no /proc access")
	}

	if got := (&Task{}).NetConnTask(); got != nil {
		t.Fatalf("NetConnTask() = %+v, want nil when collection fails", got)
	}
}

// 采集成功时按状态原样返回，确保 nil 语义只用于失败分支。
func TestNetConnTaskReturnsSnapshotOnSuccess(t *testing.T) {
	original := collectTCPConnections
	t.Cleanup(func() { collectTCPConnections = original })
	collectTCPConnections = func() (psutil.TCPConnStat, error) {
		return psutil.TCPConnStat{
			Total:       52,
			Established: 31,
			TimeWait:    12,
			Listen:      6,
			CloseWait:   3,
		}, nil
	}

	got := (&Task{}).NetConnTask()
	if got == nil {
		t.Fatal("NetConnTask() = nil, want snapshot")
	}
	want := NetConnReport{Total: 52, Established: 31, TimeWait: 12, Listen: 6, CloseWait: 3}
	if *got != want {
		t.Fatalf("NetConnTask() = %+v, want %+v", *got, want)
	}
}
