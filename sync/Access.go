package part

import (
	"sync/atomic"
)

// 代码是否可以继续执行
type Access struct {
	state atomic.Int64
	count atomic.Int64
}

// 申请开始，如true则可以执行，false则不能执行
//
// 为true后，必须执行Out或OutAndOff
func (t *Access) In() (ok bool) {
	t.count.Add(1)
	if t.state.Load()&0b10 == 0b10 {
		t.Out()
		return false
	}
	return true
}

// 执行结束退出
func (t *Access) Out() {
	if cu := t.count.Add(-1); cu == 0 {
		t.state.CompareAndSwap(0b10, 0b11)
	} else if cu < 0 {
		panic("")
	}
}

// 执行结束退出并不再允许新申请
func (t *Access) OutAndOff() {
	t.state.Or(0b10)
	t.Out()
}

// 不再允许新申请
func (t *Access) Off() {
	t.state.Or(0b10)
	if t.count.Load() == 0 {
		t.state.CompareAndSwap(0b10, 0b11)
	}
}

// 是否不再允许新申请
//
// 注意：这里判断的是 0b10（"已关闭/不再允许新申请"）位，
// 而不是 0b01（"已完全排空"）位。In() 在 0b10 置位时就会拒绝新申请，
// 因此 IsOff() 必须在 Off()/OutAndOff() 之后立即返回 true，
// 而不应等待所有在途申请 Out() 排空。
func (t *Access) IsOff() bool {
	return t.state.Load()&0b10 == 0b10
}
