package ctx

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

func TestMain13(t *testing.T) {
	t.Parallel()
	ctx1, done1 := WithWait(context.Background(), 0, time.Second*2)
	go func() {
		ctx2, done2 := WaitCtx(ctx1)
		defer done2()
		time.AfterFunc(time.Millisecond*100, func() { done1() })
		<-ctx2.Done()
		time.Sleep(time.Millisecond * 200)
	}()
	time.Sleep(time.Millisecond * 200)
	if e := done1(true); e != nil {
		t.Fatal(e)
	}
}

func TestMain12(t *testing.T) {
	t.Parallel()
	ctx1, done1 := WithWait(context.Background(), 0, time.Second*2)
	ctx2, done2 := WithWait(ctx1, 0, time.Second*2)
	go func() {
		ctx3, done3 := WaitCtx(ctx2)
		defer done3()
		<-ctx3.Done()
	}()
	time.Sleep(time.Second)
	if e := done2(); e != nil {
		t.Fatal(e)
	}
	if e := done1(); e != nil {
		t.Fatal(e)
	}
}

func TestMain11(t *testing.T) {
	t.Parallel()
	ctx1, done1 := WithWait(context.Background(), 0, time.Second*2)
	ctx2, _ := WithWait(ctx1, 0, time.Second*2)
	go func() {
		ctx3, done3 := WaitCtx(ctx2)
		defer done3()
		<-ctx3.Done()
	}()
	time.Sleep(time.Second)
	if e := done1(); e == nil {
		t.Fatal(e)
	}
}

func TestMain10(t *testing.T) {
	t.Parallel()
	ctx1, done := WithWait(context.Background(), 0, time.Second*2)
	go func() {
		ctx2, done2 := WaitCtx(ctx1)
		_, done3 := WaitCtx(ctx2)
		defer done2()
		defer done3()
		<-ctx2.Done()
	}()
	time.Sleep(time.Second)
	if e := done(); e != nil {
		t.Fatal(e)
	}
}

func TestMain9(t *testing.T) {
	t.Parallel()
	ctx1, done := WithWait(context.Background(), 0, time.Second*2)
	go func() {
		ctx2, done2 := WaitCtx(ctx1)
		_, _ = WaitCtx(ctx2)
		defer done2()
		<-ctx2.Done()
	}()
	time.Sleep(time.Second)
	if e := done(); e == nil {
		t.Fatal(e)
	}
}

func TestMain(t *testing.T) {
	t.Parallel()
	ctx1, done := WithWait(context.Background(), 1, time.Second*2)
	t0 := time.Now()
	go func() {
		ctx2, done1 := WaitCtx(ctx1)
		defer done1()
		<-ctx2.Done()
		if time.Since(t0) < time.Millisecond*100 {
			t.Fail()
		}
		time.Sleep(time.Second)
	}()
	time.Sleep(time.Second)
	t1 := time.Now()
	if done() != nil {
		t.Fatal()
	}
	if time.Since(t1) < time.Second {
		t.Fail()
	}
}

func TestMain5(t *testing.T) {
	t.Parallel()
	ctx1, done := WithWait(context.Background(), 1)
	t0 := time.Now()
	go func() {
		ctx2, done1 := WaitCtx(ctx1)
		defer done1()
		<-ctx2.Done()
		if time.Since(t0) < time.Millisecond*100 {
			t.Fail()
		}
		time.Sleep(time.Millisecond * 200)
	}()
	time.Sleep(time.Millisecond * 200)
	t1 := time.Now()
	if done() != nil {
		t.Fatal()
	}
	if time.Since(t1) < time.Millisecond*100 {
		t.Fail()
	}
	if !errors.Is(done(), ErrDoneCalled) {
		t.Fatal()
	}
}

func TestMain7(t *testing.T) {
	t.Parallel()
	ctx1, done := WithWait(context.Background(), 1, time.Second*2)
	go func() {
		ctx2, done1 := WaitCtx(ctx1)
		go func() {
			time.Sleep(time.Millisecond * 500)
			done1()
		}()
		t1 := time.Now()
		<-ctx2.Done()
		if time.Since(t1)-time.Millisecond*500 > time.Millisecond*100 {
			t.Fatal()
		}
		time.Sleep(time.Second)
	}()
	time.Sleep(time.Second)
	t1 := time.Now()
	if done() != nil {
		t.Fatal()
	}
	if time.Since(t1) > time.Second {
		t.Fatal()
	}
}

func TestMain6(t *testing.T) {
	t.Parallel()
	ctx1, done := WithWait(context.Background(), 1, time.Second*2)
	go func() {
		ctx2, done1 := WaitCtx(ctx1)
		go func() {
			time.Sleep(time.Millisecond * 500)
			done1()
		}()
		t1 := time.Now()
		<-ctx2.Done()
		done1()
		if time.Since(t1)-time.Millisecond*500 > time.Millisecond*100 {
			t.Fatal()
		}

		ctx3, done2 := WaitCtx(ctx1)
		defer done2()
		<-ctx3.Done()
		time.Sleep(time.Second)
	}()
	time.Sleep(time.Second)
	t1 := time.Now()
	if done() != nil {
		t.Fatal()
	}
	if time.Since(t1) < time.Second {
		t.Fatal()
	}
}

func TestMain1(t *testing.T) {
	t.Parallel()
	ctx1, done := WithWait(context.Background(), 1, time.Second)
	t0 := time.Now()
	go func() {
		ctx2, _ := WaitCtx(ctx1)
		<-ctx2.Done()
		if time.Since(t0) < time.Millisecond*100 {
			t.Fail()
		}
	}()
	time.Sleep(time.Second)

	if !ErrWaitTo.M.InAction(done()) {
		t.Fatal()
	}
}

func TestMain2(t *testing.T) {
	t.Parallel()
	ctx1, done := WithWait(context.Background(), 0, time.Second)
	t0 := time.Now()
	go func() {
		time.Sleep(time.Second)
		ctx2, done := WaitCtx(ctx1)
		defer done()
		<-ctx2.Done()
		if time.Since(t0) < time.Millisecond*100 {
			t.Fail()
		}
	}()
	if !errors.Is(done(), ErrNothingWait) {
		t.Fatal()
	}
}

func TestMain3(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	val := Value[error]{}
	ctx = val.LinkCtx(ctx)
	PutVal(ctx, &val, errors.New("aaa"))
	if val.Get().Error() != "aaa" {
		t.Fatal()
	}
}

func TestMain4(t *testing.T) {
	t.Parallel()
	ctx := CarryCancel(context.WithCancel(context.Background()))
	time.AfterFunc(time.Millisecond*500, func() {
		if CallCancel(ctx) != nil {
			t.Fail()
		}
	})
	n := time.Now()
	<-ctx.Done()
	if time.Since(n) < time.Millisecond*500 {
		t.Fail()
	}
}

func TestMain8(t *testing.T) {
	t.Parallel()

	ctx1, cancle1 := context.WithCancel(t.Context())

	ctx2, cancle2 := context.WithCancel(t.Context())
	NewMergeCtx().MergeCtx(ctx1, cancle1).MergeCtx(ctx2, cancle2)

	time.AfterFunc(time.Second, func() {
		cancle1()
	})

	<-ctx2.Done()
}

func TestMain17(t *testing.T) {
	t.Parallel()

	ctx1, cancle1 := context.WithCancel(t.Context())
	ctx2, _ := context.WithCancel(t.Context())
	ctx3, cancle3 := context.WithCancel(t.Context())
	NewMergeCtx().MergeCtx(ctx1, cancle1).MergeCtx(ctx2).MergeCtx(ctx3, cancle3)

	time.AfterFunc(time.Second, func() {
		cancle1()
	})
	<-ctx3.Done()

	select {
	case <-ctx2.Done():
		t.Fatal()
	default:
	}
}

func TestMain14(t *testing.T) {
	t.Parallel()

	ctx1, cancle1 := context.WithCancel(t.Context())
	ctx2, cancle2 := context.WithCancel(t.Context())
	NewMergeCtx().MergeCtx(ctx1, cancle1).MergeCtx(ctx2, cancle2)

	time.AfterFunc(time.Second, func() {
		cancle2()
	})

	<-ctx2.Done()
	select {
	case <-ctx1.Done():
		t.Fatal()
	default:
	}
}

// TestContextKeyCollision 用于锁定/证明 context 私有 key 的“零大小指针冲突”缺陷。
//
// 缺陷描述：Ctx.go 的私有 key 若使用零大小类型指针（如 `&struct{}{}` 或
// `new(struct{})`），由于 Go 允许所有零大小变量共享同一地址（gc 运行时为
// runtime.zerobase），该 key 便不再唯一，会与其它以零大小指针作为 context key
// 的代码冲突，导致 context 值链上的私有值被覆盖或读到他人的值。
//
// 当前实现为 `ptr = new(int)`（非零大小、地址唯一），本用例应通过；一旦 ptr 被
// 改回任意零大小指针，本用例将失败并指出根因，从而证明该缺陷。
func TestContextKeyCollision(t *testing.T) {
	t.Parallel()

	// 根因断言：ptr 指向的类型不能是零大小，否则其地址不唯一（与运行时是否
	// 复用地址无关，零大小由语言规范决定）。
	if unsafe.Sizeof(*ptr) == 0 {
		t.Fatalf("私有 context key 指向零大小类型（unsafe.Sizeof=0），会与其他零大小 key 冲突")
	}

	// 模拟其他库/中间件用另一个零大小指针作为 key 存放数据。
	base := context.WithValue(context.Background(), new(struct{}), "another package")

	// 私钥必须唯一：不得读到他人用零大小 key 存放的值。
	if v := base.Value(ptr); v != nil {
		t.Fatalf("私有 context key 与零大小 key 冲突：期望 nil，实际取到 %#v", v)
	}
}

// TestWaitBrokenByContextKeyCollision 从功能层面锁定/证明同一个缺陷：当 context
// 被中间件用另一个零大小 key 包裹后，WaitCtx 的等待者会因私钥冲突而无法登记到
// 主 context，使 WithWait 的 done 错误地返回 ErrNothingWait（明明存在等待者）。
//
// 当前 `ptr = new(int)` 下通过；若 ptr 为零大小指针则失败。
func TestWaitBrokenByContextKeyCollision(t *testing.T) {
	t.Parallel()

	mainCtx, mainDone := WithWait(context.Background(), 0, time.Second)

	// 中间件用另一个零大小 key 包裹 context。
	wrapped := context.WithValue(mainCtx, new(struct{}), "middleware")

	// 在包裹后的 context 上创建一个等待者。
	childCtx, childDone := WaitCtx(wrapped)
	go func() {
		<-childCtx.Done()
		childDone()
	}()

	// 已存在等待者，done 不应返回 ErrNothingWait；若私钥冲突，WaitCtx 无法登记，
	// 未修复时会错误返回 ErrNothingWait。
	if err := mainDone(); errors.Is(err, ErrNothingWait) {
		t.Fatalf("存在 WaitCtx 等待者时，WithWait 的 done 却返回了 ErrNothingWait：零大小 context key 冲突导致等待者未被记录")
	}
}

func TestWithWaitChildTimeoutPrematureParentDone(t *testing.T) {
	t.Parallel()

	// 父：期望 1 个子节点，给足够长的超时。
	parent, parentDone := WithWait(context.Background(), 1, time.Second*2)

	// 子：作为父的 1 个子节点，超时很短，便于触发 ErrWaitTo。
	child, childDone := WithWait(parent, 0, time.Millisecond*50)

	// 给子节点挂一个“孙”等待者，并让它（在子被取消后）继续运行较长时间，
	// 以便在子 done 超时返回之后，子节点的子树仍处于运行状态。
	var subtreeFinished atomic.Bool
	gc, gcDone := WaitCtx(child)
	go func() {
		<-gc.Done()
		time.Sleep(time.Second) // 子树在子 done 超时后仍存活
		gcDone()                // 子树此刻才真正结束
		subtreeFinished.Store(true)
	}()

	if err := childDone(); !ErrWaitTo.M.InAction(err) {
		t.Fatalf("child done: 期望 ErrWaitTo，实际 %v", err)
	}

	err := parentDone()
	if err != nil || subtreeFinished.Load() {
		t.Fatal()
	}
}

// TestValueConcurrentRace 证明 Ctx.go 中 Value[T] 的缺陷。
//
// Value.Get/Set 直接读写 data 字段且没有任何同步；而该类型的使用场景（见文件顶部
// Value 的示例）正是跨 goroutine 传递数据：一处 PutVal 写入，另一处 Get 读取。
// 并发调用 Get/Set 构成数据竞争（data race），可产生“撕裂读”——读到只写入了一半
// 的值，属于未定义行为。
//
// 本用例让一个 goroutine 持续写入 A==B 的 pair，另一处持续读取并校验 A==B。
// 一旦缺乏同步导致撕裂读，就会出现 A != B，从而稳定复现该缺陷。
// 使用 `go test -race` 运行也会直接报告 data race。
func TestValueConcurrentRace(t *testing.T) {
	type pair struct{ A, B int64 }

	v := Value[pair]{}
	v.Set(pair{A: 0, B: 0})

	var stop atomic.Bool
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for i := int64(1); ; i++ {
			if stop.Load() {
				return
			}
			v.Set(pair{A: i, B: i})
		}
	}()

	var gotA, gotB int64
	torn := false
	for j := 0; j < 5_000_000; j++ {
		p := v.Get()
		if p.A != p.B {
			gotA, gotB, torn = p.A, p.B, true
			break
		}
	}
	stop.Store(true)
	<-writerDone

	if torn {
		t.Fatalf("Value.Get/Set 并发访问出现撕裂读（A=%d, B=%d）：证明其缺乏同步、存在数据竞争", gotA, gotB)
	}
}

// TestWithWaitTimeoutFalsePositive 证明 WithWait 的 done 在“已成功等到子节点结束”时
// 仍可能错误地返回 ErrWaitTo。
//
// 缺陷根因（见 Ctx.go done 实现）：
//   - 等待子节点结束时采用固定 100ms 间隔轮询（sleepDru）；
//   - 两个等待循环（planC、actualC）都以 `Load() > 0` 作为退出条件，命中 0 即退出，
//     不会再检查时间；
//   - 但循环退出后又追加了一次 `time.Since(be) > to[0]` 的超时检查。
//
// 于是只要子节点在超时时间内已经结束，而“最后一次轮询 Sleep”把观察时刻推过了
// 超时时间，done 就会把一次成功的等待误报成 ErrWaitTo。
//
// 本用例：超时 50ms，子节点在约 10ms 时就已完成（远早于超时），但 done 直到约
// 100ms 的轮询点才观察到计数归零，随后命中末尾的超时检查，错误返回 ErrWaitTo。
func TestWithWaitTimeoutFalsePositive(t *testing.T) {
	t.Parallel()

	parent, done := WithWait(context.Background(), 1, time.Millisecond*50)
	_, childDone := WaitCtx(parent)

	start := time.Now()
	res := make(chan error, 1)
	go func() { res <- done() }()

	// 先确认 done 已进入轮询阶段（此时 actualC==1），再在远早于 50ms 超时的
	// 10ms 处结束子节点。
	time.Sleep(time.Millisecond * 10)
	childDone()

	err := <-res
	if ErrWaitTo.M.InAction(err) {
		t.Fatalf("子节点在约 10ms 时已结束（超时 50ms），done 却返回 %v %v）：超时判断存在误报", err, time.Since(start))
	}
	if err != nil {
		t.Fatalf("done: %v", err)
	}
}

// TestWithWaitFinWaitToFalsePositive 证明 WithWait 的 done 在“根本没有发生等待”时也会
// 错误地返回 ErrFinWaitTo。
//
// 缺陷根因（见 Ctx.go 中 done 的实现）：
//   - planC、actualC 两个等待循环都以计数归零作为退出条件，循环体内已经完成了超时判断；
//   - 但两个循环退出之后，又追加了一次 `time.Since(be) > to[0]` 的检查。
//
// 该检查把 done 自身的固定开销（若干次原子读 + 取时间）也计入了“等待耗时”。因此，当所有
// 子节点在 done() 被调用之前就早已结束、done 根本不会进入任何等待循环时，只要 to 足够小
// （例如 0 或 1ns），这条多余的检查仍会命中并返回 ErrFinWaitTo。
//
// 期望：既然自始至终没有发生任何等待，done 应返回 nil；实际：返回 ErrFinWaitTo。
func TestWithWaitFinWaitToFalsePositive(t *testing.T) {
	t.Parallel()

	for _, to := range []time.Duration{0, time.Nanosecond} {
		to := to
		// planNum=1：子节点在 done() 之前就已完成（planC==0 且 actualC==0），
		// 因此 done 内部的两个等待循环都不会执行。
		parent, done := WithWait(context.Background(), 1, to)
		_, childDone := WaitCtx(parent)
		childDone()

		if err := done(); err != nil {
			t.Fatalf("to=%v：所有子节点在 done() 调用前均已完成、done 内没有任何等待，却返回 %v（末尾多余的 ErrFinWaitTo 检查把自身开销也算作等待耗时）", to, err)
		}
	}
}

// TestMergeCtxLateAttachNotCancelled 证明 MergeCtx 的取消传播是“一次性”的：当上游已经
// 结束、且中间节点未携带 cancle（Ctx.go 文档明确支持“不传 cancle”的用法）时，之后才被
// 连接进序列的下游 ctx 不会被取消，违反了 MergeCtx 的约定：
//
//	当本cancle(或者Done)或上级cancle(或者Done)时，本ctx及后续的ctx将取消
//
// 根因：MergeCtx 为每个节点启动的 goroutine 在 select 到 t.ctx.Done()/ctx.Done() 后，
// 只遍历“当次”已有的 child 链便退出；上游结束后才加入的节点不在任何仍在运行的传播
// goroutine 的监听范围内，因此永远不会被取消。
func TestMergeCtxLateAttachNotCancelled(t *testing.T) {
	t.Parallel()

	ctx1, cancel1 := context.WithCancel(t.Context())
	ctx2, cancel2 := context.WithCancel(t.Context()) // 中间节点：不传入 cancle
	ctx3, cancel3 := context.WithCancel(t.Context())
	_ = cancel2

	seq := NewMergeCtx()
	a := seq.MergeCtx(ctx1, cancel1) // a 代表 ctx1

	// 先让上游结束，并等待 a 的传播 goroutine 退出（此时 a.child 仍为 nil）。
	cancel1()
	<-ctx1.Done()
	time.Sleep(time.Millisecond * 50)

	// 上游结束后才连接中间节点（无 cancle）。b 的传播 goroutine 会因 ctx1 已 Done 而
	// 立即触发并退出（此时 b.child 仍为 nil）。
	b := a.MergeCtx(ctx2)
	time.Sleep(time.Millisecond * 50)

	// 再连接下游节点。c 的传播 goroutine 只监听 ctx2 与 ctx3，二者都未结束，因此一直阻塞；
	// 而 ctx1 的传播 goroutine 早已退出，于是 ctx3 永远不会被取消。
	b.MergeCtx(ctx3, cancel3)

	select {
	case <-ctx3.Done():
		// 期望：上游 ctx1 已 Done，后连接的下游 ctx3 也应被取消。
	case <-time.After(time.Second):
		t.Fatalf("上游 ctx1 已结束，但之后连接进序列的下游 ctx3 未被取消：MergeCtx 的取消传播未覆盖在上游结束后才加入的节点")
	}
}

// TestMergeCtxDeepLateAttachNotCancelled 从功能层面证明上述 checkcancle 缺陷。
//
// 场景：取消由上游发生，且链中间存在【两个】未携带 cancle 的节点（文档明确支持“不传
// cancle”的用法）。此时把带 cancle 的下游节点“在上游结束之后”连接进序列，MergeCtx
// 依赖 checkcancle 判断是否应立即取消该下游节点。
//
// 由于 checkcancle 只检查直接父节点、丢弃了祖先的检查结果：
//   - 连接 d 时，d 的直接父节点 c 的 ctx(ctx3) 仍存活，于是 checkcancle 返回 false；
//   - 更上层的祖先 a 的 ctx(ctx1) 早已 Done，却没有被检查到；
//   - 结果 cancel4 不会被调用，ctx4 永不被取消，违反 MergeCtx 的约定。
//
// 期望：上游 ctx1 已 Done，后连接的下游 ctx4 应被取消；实际：ctx4 不会被取消。
func TestMergeCtxDeepLateAttachNotCancelled(t *testing.T) {
	t.Parallel()

	ctx1, cancel1 := context.WithCancel(t.Context())
	ctx2, cancel2 := context.WithCancel(t.Context())
	ctx3, cancel3 := context.WithCancel(t.Context())
	ctx4, cancel4 := context.WithCancel(t.Context())
	defer cancel2()
	defer cancel3()
	defer cancel4()

	seq := NewMergeCtx()
	a := seq.MergeCtx(ctx1, cancel1) // a 代表 ctx1

	// 先让上游结束，并等待 a 的传播 goroutine 在当前（下游为空）链上执行完毕。
	cancel1()
	<-ctx1.Done()

	// 连接一个不带 cancle 的中间节点 b。b 的传播 goroutine 监听已 Done 的 ctx1，
	// 会立即触发并遍历当时的链——此刻 b 之后还没有任何节点，于是它就此结束。
	b := a.MergeCtx(ctx2)
	// 留足时间让上述传播 goroutine 跑完并退出，避免它稍后遍历到新连接的下游节点而
	// 干扰本用例（否则测试可能被该 goroutine 意外“救活”而误判为通过）。
	time.Sleep(time.Millisecond * 200)

	// 再连接另一个不带 cancle 的中间节点 c，其传播 goroutine 监听仍存活的 ctx2，阻塞。
	c := b.MergeCtx(ctx3)
	time.Sleep(time.Millisecond * 50)

	// 最后连接带 cancle 的下游节点 d。此时 checkcancle(c) 本应沿祖先链发现 ctx1 已
	// Done 并立即取消 ctx4；但缺陷使它只检查 c 的直接父节点 b（其 ctx2 存活）而返回
	// false，于是 cancel4 不会被调用，ctx4 永不被取消。
	c.MergeCtx(ctx4, cancel4)

	select {
	case <-ctx4.Done():
		// 期望路径：上游 ctx1 已 Done，下游 ctx4 应被取消。
	case <-time.After(time.Second):
		t.Fatalf("上游 ctx1 已结束，但之后连接进序列的下游 ctx4 未被取消：checkcancle 仅检查直接父节点、丢弃了更上层祖先的检查结果")
	}
}

// procCPUTime 读取当前进程累计消耗的 CPU 时间（用户态 + 内核态）。
//
// /proc/self/stat 中第 14、15 字段 utime、stime 的单位固定为 USER_HZ(=100)，
// 因此 tick 数除以 100 即秒。ok=false 表示当前平台/环境无法读取（如非 Linux），
// 调用方应跳过依赖该度量的断言。
func procCPUTime() (time.Duration, bool) {
	b, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		return 0, false
	}
	s := string(b)
	// comm 字段（括号内）可能包含空格，故从最后一个 ')' 之后开始解析。
	i := strings.LastIndexByte(s, ')')
	if i < 0 {
		return 0, false
	}
	f := strings.Fields(s[i+1:])
	// f[0] 是进程状态（stat 第 3 字段），故 utime(第 14 字段) 位于 f[11]、stime(第 15 字段) 位于 f[12]。
	if len(f) < 13 {
		return 0, false
	}
	ut, err1 := strconv.ParseInt(f[11], 10, 64)
	st, err2 := strconv.ParseInt(f[12], 10, 64)
	if err1 != nil || err2 != nil {
		return 0, false
	}
	return time.Duration(ut+st) * time.Second / 100, true
}

// TestWithWaitDoneBusyWait 证明 WithWait 返回的 done 在“等待子节点结束”期间采用忙等自旋，
// 等待多久就占满 CPU 多久，而不是像正常等待那样阻塞（sleep/chan/Cond）。
//
// 缺陷根因（见 Ctx.go 中 done 的实现）：planC、actualC 两个等待循环在计数未归零时，
// 只调用 runtime.Gosched() 让出时间片，没有任何 sleep 或阻塞：
//
//	for ctx.actualC.Load() > 0 {
//		if len(to) > 0 && time.Since(be) > to[0] {
//			return ErrWaitTo.ErrActWaitTo
//		}
//		runtime.Gosched() // 只是让出时间片，本 goroutine 立刻会被重新调度，等价于空转
//	}
//
// Gosched 不会让 goroutine 进入阻塞状态，因此在“子节点迟迟不结束”这一正常超时场景下，
// done 会把整段等待时间全部转化为 CPU 空转。而 done 在生产代码中常被传入 30s 级别的
// 超时（如 msgq 中 WithWait(context.Background(), 1, time.Second*30)），一旦子节点
// 不能及时结束，done 就会在最长 30s 内持续占满一个 CPU 核心。
//
// 期望：等待期间几乎不消耗 CPU（阻塞等待）。
// 实际：本机实测等待 400ms 期间消耗约 640ms（约为等待时长的 1.6 倍）CPU 时间。
//
// 注意：本用例刻意不调用 t.Parallel()，以保证 CPU 时间度量不受同包其他用例干扰。
func TestWithWaitDoneBusyWait(t *testing.T) {
	// 标定：先确认本环境能可靠度量进程 CPU 时间（50ms 忙等应测得 ≈50ms 的 CPU 时间）。
	cpuCalStart, ok := procCPUTime()
	if !ok {
		t.Skip("当前环境无法读取 /proc/self/stat，跳过 CPU 占用检测")
	}
	calWall := time.Now()
	cnt := 0
	for time.Since(calWall) < time.Millisecond*50 {
		cnt++
	}
	_ = cnt
	cpuCalEnd, _ := procCPUTime()
	if cpuCalEnd-cpuCalStart < time.Millisecond*20 {
		t.Skipf("无法可靠度量进程 CPU 时间（忙等 50ms 仅测得 %v），跳过", cpuCalEnd-cpuCalStart)
	}

	// 构造一个“必须等待”的场景：子节点注册后永不调用其 done，
	// 于是父 done 会等待到 400ms 超时（并返回 ErrActWaitTo）。
	mainCtx, mainDone := WithWait(context.Background(), 0, time.Millisecond*400)
	_, childDone := WaitCtx(mainCtx)
	_ = childDone // 故意不调用，迫使 mainDone 进入等待循环

	cpuBefore, ok := procCPUTime()
	if !ok {
		t.Skip("当前环境无法读取 /proc/self/stat，跳过 CPU 占用检测")
	}
	start := time.Now()
	err := mainDone()
	elapsed := time.Since(start)
	cpuAfter, _ := procCPUTime()

	// 先确认确实发生了等待，且返回的是超时错误。
	if !ErrWaitTo.M.InAction(err) {
		t.Fatalf("done() 未进入等待：期望返回 ErrWaitTo，实际为 %v", err)
	}
	if elapsed < time.Millisecond*300 {
		t.Fatalf("done() 的等待时长过短（%v），无法度量忙等", elapsed)
	}

	cpu := cpuAfter - cpuBefore
	// 阻塞式等待（sleep/chan/Cond）的 CPU 占用应远小于等待时长，这里取 50% 作为阈值。
	if cpu > elapsed/2 {
		t.Fatalf("done() 在等待子节点 %v 期间消耗了 %v 的 CPU 时间（约为等待时长的 %.0f%%）："+
			"等待循环使用 runtime.Gosched() 忙等自旋，而非阻塞等待", elapsed, cpu, float64(cpu)*100/float64(elapsed))
	}
}

// TestMergeCtxCancelPropagationMissesIntermediateAncestor 证明重构后的 MergeCtx 取消传播存在缺陷。
//
// 文档约定（见 Ctx.go 中 MergeCtx 的注释）：
//
//	当本cancle(或者Done)或上级cancle(或者Done)时，本ctx及后续的ctx将取消
//
// 但重写后的实现为每个“携带 cancle 的节点”仅启动一个 goroutine，该 goroutine 只监听三类信号：
//   - 直接父节点的 ctx：t.ctx.Done()；
//   - 最近的“携带 cancle 祖先”的 ctx：childCtx.findPreCanCancle().ctx.Done()；
//   - 自身 ctx：ctx.Done()（命中后什么都不做）。
//
// 对夹在“直接父节点”与“最近的携带 cancle 祖先”之间、且未携带 cancle 的祖先节点，
// 其 ctx 被取消时不在任何 goroutine 的监听范围内，于是取消不会向下游传播——这违反了
// 上面的约定，也是相对旧实现（单个 goroutine 命中后沿 child 链前向遍历并逐个 cancle）
// 的功能回归。
//
// 本用例构造 root → a(无 cancle) → b(无 cancle) → c(无 cancle) → d(携带 cancle)，
// 随后取消位于中间的 b 的 ctx(ctxB)。期望下游 d 的 ctx 被取消；实际不会（select 超时），
// 从而证明该缺陷。
func TestMergeCtxCancelPropagationMissesIntermediateAncestor(t *testing.T) {
	t.Parallel()

	ctxA, cancelA := context.WithCancel(t.Context())
	ctxB, cancelB := context.WithCancel(t.Context()) // 位于中间、未携带 cancle 的祖先：本用例取消它
	ctxC, cancelC := context.WithCancel(t.Context())
	ctxD, cancelD := context.WithCancel(t.Context())
	defer cancelA()
	defer cancelC()
	defer cancelD()

	seq := NewMergeCtx()
	a := seq.MergeCtx(ctxA)   // 无 cancle
	b := a.MergeCtx(ctxB)     // 无 cancle，b.ctx = ctxB
	c := b.MergeCtx(ctxC)     // 无 cancle
	c.MergeCtx(ctxD, cancelD) // 携带 cancle 的下游 d

	// 取消“中间祖先” b 的 ctx：它既不是 d 的直接父节点（c），也不是最近的携带 cancle 祖先。
	cancelB()

	select {
	case <-ctxD.Done():
		// 期望路径：上级 b 已 Done，下游 d 应被取消。
	case <-time.After(time.Second):
		t.Fatalf("中间祖先 ctxB 已 Done，但下游 ctxD 未被取消：取消传播遗漏了未携带 cancle 的中间祖先（违反 MergeCtx 文档约定）")
	}
}

// TestMergeCtxCancelPropagationBaseline 作为上述缺陷的对照基线：当被取消的是“直接父节点”
// 或“最近的携带 cancle 祖先”时，传播是正常的；只有“中间未携带 cancle 的祖先”被取消时
// 才会丢失传播。两个子场景均应通过，用以说明缺陷的边界。
func TestMergeCtxCancelPropagationBaseline(t *testing.T) {
	t.Parallel()

	// 子场景 1：取消直接父节点 c 的 ctx → 下游 d 应被取消。
	t.Run("direct_parent_done", func(t *testing.T) {
		t.Parallel()
		ctxA, cancelA := context.WithCancel(t.Context())
		ctxB, cancelB := context.WithCancel(t.Context())
		ctxC, cancelC := context.WithCancel(t.Context())
		ctxD, cancelD := context.WithCancel(t.Context())
		defer cancelA()
		defer cancelB()
		defer cancelD()

		seq := NewMergeCtx()
		a := seq.MergeCtx(ctxA) // 无 cancle
		b := a.MergeCtx(ctxB)   // 无 cancle
		c := b.MergeCtx(ctxC)   // 无 cancle，d 的直接父节点
		c.MergeCtx(ctxD, cancelD)

		cancelC() // 取消直接父节点 c 的 ctx
		select {
		case <-ctxD.Done():
		case <-time.After(time.Second):
			t.Fatalf("直接父节点 ctxC Done，但下游 ctxD 未被取消")
		}
	})

	// 子场景 2：取消最近的携带 cancle 祖先 a 的 ctx → 下游 d 应被取消。
	t.Run("nearest_cancle_ancestor_done", func(t *testing.T) {
		t.Parallel()
		ctxA, cancelA := context.WithCancel(t.Context())
		ctxB, cancelB := context.WithCancel(t.Context())
		ctxC, cancelC := context.WithCancel(t.Context())
		ctxD, cancelD := context.WithCancel(t.Context())
		defer cancelB()
		defer cancelC()
		defer cancelD()

		seq := NewMergeCtx()
		a := seq.MergeCtx(ctxA, cancelA) // 携带 cancle
		b := a.MergeCtx(ctxB)            // 无 cancle
		c := b.MergeCtx(ctxC)            // 无 cancle
		c.MergeCtx(ctxD, cancelD)        // 携带 cancle

		cancelA() // 取消最近的携带 cancle 祖先的 ctx
		select {
		case <-ctxD.Done():
		case <-time.After(time.Second):
			t.Fatalf("最近的携带 cancle 祖先 ctxA Done，但下游 ctxD 未被取消")
		}
	})
}

// TestMergeCtxNilCancelPanic 证明 MergeCtx 在“显式传入 nil cancle”时会触发空指针崩溃。
//
// 缺陷根因（见 Ctx.go 中 MergeCtx 的实现）：传入的 cancle 为可变参数，当调用方显式传入一个
// nil（例如 MergeCtx(ctx, maybeNil) 中 maybeNil 恰为 nil）时，len(cancle) > 0 成立，于是走：
//
//	} else {
//		childCtx.ctx = ctx
//	}
//	go func() {
//		select {
//		case <-t.ctx.Done():
//			cancle[0]() // cancle[0] == nil 时 HERE 发生 nil pointer dereference
//		case <-ctx.Done():
//		}
//	}()
//
// 即传播 goroutine 会无条件调用 cancle[0]。一旦上游 ctx 被取消，就会调用 nil，
// 发生不可恢复的运行时 panic，导致整个进程崩溃。重构前的实现会先判断 cancle != nil
// 再调用（`if cancle != nil { cancle() }`），因此这是重构引入的回归。
//
// 由于 panic 发生在 MergeCtx 内部启动的 goroutine 中，无法在本进程内 recover，本用例通过
// 子进程运行该场景来安全复现并断言崩溃：子进程一旦崩溃（nil pointer dereference），
// 本用例即失败并指出根因；若该缺陷被修复（如将 nil 视作未传入），子进程将正常退出，用例通过。
func TestMergeCtxNilCancelPanic(t *testing.T) {
	const envKey = "CTX_MERGE_NIL_CANCEL_CHILD"

	if os.Getenv(envKey) == "1" {
		// 子进程：构造“上游节点 + 一个显式传入 nil cancle 的下游节点”，然后取消上游。
		ctxA, cancelA := context.WithCancel(context.Background())
		seq := NewMergeCtx()
		a := seq.MergeCtx(ctxA, cancelA)
		_ = a.MergeCtx(context.Background(), nil) // 显式 nil cancle
		cancelA()                                 // 上游取消 -> 传播 goroutine 执行 cancle[0]() == nil
		// 留出时间让传播 goroutine 运行并触发 panic。
		time.Sleep(time.Millisecond * 500)
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestMergeCtxNilCancelPanic$", "-test.count=1")
	cmd.Env = append(os.Environ(), envKey+"=1")
	out, err := cmd.CombinedOutput()
	if err == nil {
		// 子进程正常退出：说明显式 nil cancle 不再导致崩溃，缺陷已不复现。
		return
	}
	if strings.Contains(string(out), "nil pointer dereference") {
		t.Fatalf("MergeCtx(ctx, nil) 在上游取消时于内部 goroutine 触发空指针崩溃，证明存在缺陷：\n%s", out)
	}
	t.Fatalf("子进程异常退出（非预期的 nil 崩溃）：%v\n%s", err, out)
}

// TestMergeCtxPropagationBreaksOnNonCancellableCtx 证明重写后的 MergeCtx 取消传播存在缺陷。
//
// 文档约定（见 Ctx.go 中 MergeCtx 的注释）：
//
//	将ctx连接到序列，当本cancle(或者Done)或上级cancle(或者Done)时，传入ctx及后续传入的ctx将取消
//
// 重写后的实现按“链”传播取消：每个节点启动一个 goroutine 监听父节点的 ctx.Done()，命中后
// 调用本节点的 cancle[0]；而下游节点则监听“本节点的 ctx.Done()”来决定是否取消。这隐含了一个
// 假设——调用 cancle[0] 一定会取消本节点传入的 ctx，从而让本节点的 ctx.Done() 触发、进而通知
// 下游。一旦该假设不成立（例如传入的 ctx 本身不可取消，Done()==nil，如 context.WithoutCancel、
// context.Background），本节点的 ctx.Done() 永远不会触发，取消传播就在该节点处静默中断，后续
// 节点永不取消——这违反了上面的文档约定。
//
// 重构前的实现会在 goroutine 中沿 child 链逐个调用各节点的 cancle，不依赖该假设，因此本场景在
// 旧实现下可正常传播（参见提交 29ea080 的 MergeCtx 实现）。
//
// 本用例构造 root -> a(携带 cancle) -> b(携带 cancle，但传入不可取消的 ctx) -> c(携带 cancle)，
// 随后取消 a 的 cancle。期望下游 c 被取消；实际传播在 b 处中断（b 的 ctx.Done() 恒为 nil），c 永不取消。
func TestMergeCtxPropagationBreaksOnNonCancellableCtx(t *testing.T) {
	t.Parallel()

	ctxA, cancelA := context.WithCancel(t.Context())

	// b 传入的 ctx 不可取消（Done()==nil），但仍为 b 显式提供一个 cancle。
	ctxB := context.WithoutCancel(context.Background())
	_, cancelB := context.WithCancel(context.Background())

	ctxC, cancelC := context.WithCancel(t.Context())

	defer cancelB()
	defer cancelC()

	seq := NewMergeCtx()
	a := seq.MergeCtx(ctxA, cancelA)
	b := a.MergeCtx(ctxB, cancelB)
	b.MergeCtx(ctxC, cancelC)

	// 取消上游 a，按文档约定应传播至 b、再到 c。
	cancelA()

	select {
	case <-ctxC.Done():
		// 期望路径：上游已取消，下游 c 应被取消。
	case <-time.After(time.Second):
		t.Fatalf("上游 a 取消后，下游 ctxC 未被取消：MergeCtx 依赖本节点 ctx.Done() 向下游传播取消，" +
			"当节点携带 cancle 但传入 ctx 不可取消(Done()==nil)时，传播在 b 处中断，违反 MergeCtx 文档约定")
	}
}

// TestCallCancelNilCarriedCancelShouldNotPanic 证明 Ctx.go 的 CarryCancel/CallCancel 存在缺陷。
//
// 缺陷根因（见 Ctx.go 中的 CarryCancel / CallCancel 实现）：
//   - CarryCancel 直接把传入的 cancelFunc 写入 context：context.WithValue(ctx, &selfCancel, cancelFunc)；
//   - CallCancel 取出后判断 `pt, ok := ctx.Value(&selfCancel).(context.CancelFunc)`，ok 为真便调用 pt()。
//
// 当调用方把一个值为 nil 的 context.CancelFunc 交给 CarryCancel（例如 cancel 变量在条件分支中
// 可能未被赋值）时，context 中存放的是“类型为 context.CancelFunc、值为 nil”的接口值：
//   - 取出的接口值本身非 nil，因此类型断言 ok == true；
//   - 但 pt 是 nil 函数值，执行 pt() 会触发 nil pointer dereference，令进程崩溃。
//
// 注意：同文件的 MergeCtx 对显式传入的 nil cancle 已做 `cancle[0] != nil` 保护（见
// TestMergeCtxNilCancelPanic），而 CarryCancel/CallCancel 缺少同等保护，属于不一致的遗漏。
//
// 期望：既然没有真正携带可用的 cancel，CallCancel 应返回 ErrNotCarryYet（与“未携带”语义一致），
// 或至少安全地不做任何事；绝不应当 panic。实际：发生 panic。
func TestCallCancelNilCarriedCancelShouldNotPanic(t *testing.T) {
	t.Parallel()

	ctx := CarryCancel(context.Background(), nil)

	var gotErr error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("CallCancel 在携带 nil cancel 时发生 panic（应返回 ErrNotCarryYet 而非崩溃）：%v", r)
			}
		}()
		gotErr = CallCancel(ctx)
	}()

	// 放宽断言：只要不 panic，返回 nil 或 ErrNotCarryYet 均可接受。
	if gotErr != nil && !errors.Is(gotErr, ErrNotCarryYet) {
		t.Fatalf("携带 nil cancel 时 CallCancel 应安全返回，实际返回 %v", gotErr)
	}
}

// TestMergeCtxInertCtxGoroutineLeak 证明 MergeCtx 对“永远不会被取消”的 context 会泄漏 goroutine。
//
// 缺陷根因（见 Ctx.go 中 MergeCtx 的实现）：每调用一次 MergeCtx 都会启动一个 goroutine，在 select
// 中同时监听父节点的 t.ctxc 与传入 ctx.Done()：
//
//	go func() {
//		select {
//		case <-t.ctxc:
//			...
//		case <-ctx.Done():
//		}
//	}()
//
// 当：
//   - t 来自 NewMergeCtx()，其 t.ctxc 为 context.Background().Done()，即 nil；且
//   - 传入的 ctx 为 context.Background()，其 Done() 亦为 nil；
//
// 两个监听分支都是对 nil channel 的接收，select 将永远阻塞，该 goroutine 再无任何退出机会。
// 于是每连接一个这样的“惰性”节点，就泄漏一个永不退出的 goroutine（正常可取消链路不会泄漏）。
//
// 为隔离测试进程内其它 goroutine 的干扰，本用例在子进程中创建若干此类节点，并通过 goroutine
// 栈转储统计阻塞在 MergeCtx 内的 goroutine 数量；若新增数量达到创建数量，即判定为泄漏。
func TestMergeCtxInertCtxGoroutineLeak(t *testing.T) {
	const envKey = "CTX_MERGE_INERT_LEAK_CHILD"

	if os.Getenv(envKey) == "1" {
		countMergeCtxGoroutines := func() int {
			buf := make([]byte, 4<<20)
			n := runtime.Stack(buf, true)
			return strings.Count(string(buf[:n]), "(*Mctx).MergeCtx.func")
		}
		const N = 40
		runtime.GC()
		time.Sleep(time.Millisecond * 50)
		before := countMergeCtxGoroutines()
		for i := 0; i < N; i++ {
			NewMergeCtx().MergeCtx(context.Background())
		}
		runtime.GC()
		time.Sleep(time.Millisecond * 100)
		after := countMergeCtxGoroutines()
		if after-before >= N {
			os.Exit(3) // 检测到泄漏
		}
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestMergeCtxInertCtxGoroutineLeak$", "-test.count=1")
	cmd.Env = append(os.Environ(), envKey+"=1")
	out, err := cmd.CombinedOutput()
	if err == nil {
		// 子进程未检测到泄漏，缺陷已不复现。
		return
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 3 {
		t.Fatalf("MergeCtx 对不可取消的 context 泄漏 goroutine：每连接一个惰性节点即泄漏一个永不退出的 goroutine\n%s", out)
	}
	t.Fatalf("子进程异常退出：%v\n%s", err, out)
}

// TestMergeCtxInertCtxGoroutineLeakNonBackground 证明 MergeCtx 针对 goroutine 泄漏的修复不完整。
//
// 现有实现用
//
//	if ctx == context.Background() {
//		return t
//	}
//
// 只特判了「恰好等于 context.Background()」这一种情况，从而使 TestMergeCtxInertCtxGoroutineLeak
// 通过。但 MergeCtx 启动的传播 goroutine 是否会永久阻塞，取决于它的两个 select 分支是否都为
// nil channel（nil channel 的接收会永远阻塞）：
//
//	go func() {
//		select {
//		case <-t.ctx.Done():
//			...
//		case <-ctx.Done():
//		}
//		innerCancle()
//	}()
//
// 因此真正决定是否泄漏的是 `ctx.Done() == nil`，而不仅仅是 `ctx == context.Background()`。
// 除 context.Background() 之外，还有许多常见 context 同样满足 `Done() == nil`：
//   - context.TODO()                                  （语义上与 Background 等价）
//   - context.WithoutCancel(x)                        （标准库提供的“不可取消”包装）
//   - context.WithValue(context.Background(), k, v)   （只携带值、未附加取消）
//
// 当这些 context 连接到 NewMergeCtx()（其 t.ctx 也是 Background，Done() 为 nil）时，两个
// select 分支都是对 nil channel 的接收，goroutine 永不退出，于是每连接一个就泄漏一个 goroutine。
// 这说明修复只覆盖了 Background 特例，并未覆盖根因。
//
// 本用例在子进程中分别连接上述三类 context，通过 goroutine 栈转储统计阻塞在 MergeCtx 内部的
// goroutine 数量；若新增数量达到创建数量，即判定为泄漏。
func TestMergeCtxInertCtxGoroutineLeakNonBackground(t *testing.T) {
	const envKey = "CTX_MERGE_INERT_LEAK_NONBG_CHILD"

	if os.Getenv(envKey) == "1" {
		countMergeCtxGoroutines := func() int {
			buf := make([]byte, 8<<20)
			n := runtime.Stack(buf, true)
			return strings.Count(string(buf[:n]), "(*Mctx).MergeCtx.func")
		}
		const N = 20
		runtime.GC()
		time.Sleep(time.Millisecond * 50)
		before := countMergeCtxGoroutines()
		for i := 0; i < N; i++ {
			NewMergeCtx().MergeCtx(context.TODO())
		}
		for i := 0; i < N; i++ {
			NewMergeCtx().MergeCtx(context.WithoutCancel(context.Background()))
		}
		for i := 0; i < N; i++ {
			NewMergeCtx().MergeCtx(context.WithValue(context.Background(), "k", "v"))
		}
		runtime.GC()
		time.Sleep(time.Millisecond * 150)
		after := countMergeCtxGoroutines()
		if after-before >= 3*N {
			os.Exit(3) // 检测到泄漏
		}
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestMergeCtxInertCtxGoroutineLeakNonBackground$", "-test.count=1")
	cmd.Env = append(os.Environ(), envKey+"=1")
	out, err := cmd.CombinedOutput()
	if err == nil {
		// 子进程未检测到泄漏，缺陷已不复现。
		return
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 3 {
		t.Fatalf("MergeCtx 仅特判了 context.Background()；对 context.TODO()/context.WithoutCancel()/"+
			"WithValue(Background) 等 Done()==nil 的 context 仍会各泄漏一个永不退出的 goroutine：\n%s", out)
	}
	t.Fatalf("子进程异常退出：%v\n%s", err, out)
}

// TestMergeCtxNilDoneNoCancleUselessGoroutine 证明 MergeCtx 目前的修复仍不完整：
// 当传入 ctx 不可取消（Done()==nil）且未携带 cancle 时，合并对取消传播没有任何贡献，
// 却仍会为每次合并启动一个“醒来后什么也不做”的 goroutine，并让它一直阻塞在父 ctx 上。
//
// 缺陷根因（见 Ctx.go 中 MergeCtx 实现）：
//
//	if ctx.Done() == nil {
//		if t.ctx.Done() != nil {
//			go func() {
//				<-t.ctx.Done()
//				if len(cancle) != 0 && cancle[0] != nil {
//					cancle[0]()
//				}
//			}()
//		}
//		return t
//	}
//
// 该 goroutine 的唯一职责是在“父 ctx 结束”时调用 cancle；当调用方没有提供 cancle 时
// （例如最常见的 MergeCtx(context.Background()/context.TODO()/WithoutCancel(x))），它被唤醒后
// 什么也不做。然而在父 ctx 结束之前它会一直存活——父 ctx 往往是长生命周期的应用级 context
// （只在进程退出时取消），于是这类“无意义 goroutine”会随合并次数无限累积，且在此期间无法回收。
//
// 注意：这与已有 TestMergeCtxInertCtxGoroutineLeak*（父为 NewMergeCtx、两个 select 分支都是
// nil channel、goroutine 永无退出机会）不同；本用例的父 ctx 是可取消的，goroutine 最终能退出，
// 但它在整个父 ctx 生命周期内纯属浪费，并且每次合并都新增一个。
//
// 本用例在子进程中先建立一个可取消的父节点，再分别合并 N 个 Background / TODO /
// WithoutCancel(Background) / WithValue(Background)（全部 Done()==nil 且不传 cancle）。
// 通过 goroutine 栈转储统计阻塞在 MergeCtx 内的 goroutine 数量；若新增数量达到 4N，即判定缺陷存在。
func TestMergeCtxNilDoneNoCancleUselessGoroutine(t *testing.T) {
	const envKey = "CTX_MERGE_NILDONE_NO_CANCLE_CHILD"

	if os.Getenv(envKey) == "1" {
		countMergeCtxGoroutines := func() int {
			buf := make([]byte, 8<<20)
			n := runtime.Stack(buf, true)
			return strings.Count(string(buf[:n]), "(*Mctx).MergeCtx.func")
		}

		// 可取消的父节点（模拟长生命周期的应用级 context，本用例期间不取消）。
		parent, cancelParent := context.WithCancel(context.Background())
		p := NewMergeCtx().MergeCtx(parent, cancelParent)

		runtime.GC()
		time.Sleep(time.Millisecond * 50)
		before := countMergeCtxGoroutines()

		// 这些 ctx 全部 Done()==nil 且不携带 cancle：对取消传播没有任何作用，不应产生 goroutine。
		const N = 20
		for i := 0; i < N; i++ {
			p.MergeCtx(context.Background())
		}
		for i := 0; i < N; i++ {
			p.MergeCtx(context.TODO())
		}
		for i := 0; i < N; i++ {
			p.MergeCtx(context.WithoutCancel(context.Background()))
		}
		for i := 0; i < N; i++ {
			p.MergeCtx(context.WithValue(context.Background(), "k", "v"))
		}

		runtime.GC()
		time.Sleep(time.Millisecond * 150)
		mid := countMergeCtxGoroutines()
		if mid-before >= 4*N {
			os.Exit(3) // 检测到无意义 goroutine 随合并次数增长
		}
		cancelParent()
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestMergeCtxNilDoneNoCancleUselessGoroutine$", "-test.count=1")
	cmd.Env = append(os.Environ(), envKey+"=1")
	out, err := cmd.CombinedOutput()
	if err == nil {
		// 子进程未检测到该缺陷（已不再为无 cancle 的惰性合并创建 goroutine）。
		return
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 3 {
		t.Fatalf("对“不可取消(ctx.Done()==nil)且未携带 cancle”的 ctx，MergeCtx 仍为每次合并启动一个仅阻塞等待父 ctx.Done()、"+
			"醒来后什么都不做的 goroutine；在父 ctx 存活期间这类 goroutine 会随合并次数无限累积：\n%s", out)
	}
	t.Fatalf("子进程异常退出：%v\n%s", err, out)
}

// TestMergeCtxNonCancellableCtxWithCancelGoroutineLeak 证明 MergeCtx 针对惰性节点的特判不完整，
// 仍会泄漏永不退出的 goroutine。
//
// 现有保护（见 Ctx.go 中 MergeCtx 的实现）：
//
//	if ctx.Done() == nil && (len(cancle) == 0 || cancle[0] == nil) {
//		return t
//	}
//
// 它只在【未提供 cancle】时跳过惰性节点；一旦提供 cancle，即便两个被监听的 channel 都为 nil
// 也会照常启动 goroutine：
//
//	go func() {
//		select {
//		case <-t.ctx.Done(): // 父 ctx 不可取消（如 NewMergeCtx 的 Background）→ nil
//		case <-ctx.Done():   // 传入 ctx 不可取消（如 context.WithoutCancel）→ nil
//		}
//		...
//	}()
//
// 当传入的 ctx 不可取消(Done()==nil)、但调用方又显式提供了 cancle，且父节点同样不可取消
// （例如 NewMergeCtx()，其 t.ctx 为 context.Background()）时，select 的两个分支都是对 nil
// channel 的接收，该 goroutine 将永久阻塞、永不退出。
//
// 更关键的是：即使调用方随后调用传入的 cancle 也无法解除阻塞——cancle 只作用于传入的 ctx，
// 而传入的 ctx 恰为不可取消的包装(context.WithoutCancel)，其 Done() 永远为 nil；父为
// Background 的 Done() 同样为 nil。于是每次这类合并都会泄漏一个无法回收的 goroutine。
//
// 本用例在子进程中创建 N 个此类节点，通过 goroutine 栈转储统计阻塞在 MergeCtx 内的
// goroutine 数量；若新增数量达到 N，即判定为泄漏。
func TestMergeCtxNonCancellableCtxWithCancelGoroutineLeak(t *testing.T) {
	const envKey = "CTX_MERGE_NONCANCEL_WITH_CANCEL_CHILD"

	if os.Getenv(envKey) == "1" {
		countMergeCtxGoroutines := func() int {
			buf := make([]byte, 8<<20)
			n := runtime.Stack(buf, true)
			return strings.Count(string(buf[:n]), "(*Mctx).MergeCtx.func")
		}
		const N = 30
		runtime.GC()
		time.Sleep(time.Millisecond * 50)
		before := countMergeCtxGoroutines()
		for i := 0; i < N; i++ {
			// 该 cancle 独立于传入 ctx，即使调用也无法解除 goroutine 的阻塞。
			_, cancel := context.WithCancel(context.Background())
			NewMergeCtx().MergeCtx(context.WithoutCancel(context.Background()), cancel)
		}
		runtime.GC()
		time.Sleep(time.Millisecond * 150)
		after := countMergeCtxGoroutines()
		if after-before >= N {
			os.Exit(3) // 检测到泄漏
		}
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestMergeCtxNonCancellableCtxWithCancelGoroutineLeak$", "-test.count=1")
	cmd.Env = append(os.Environ(), envKey+"=1")
	out, err := cmd.CombinedOutput()
	if err == nil {
		// 子进程未检测到泄漏，缺陷已不复现。
		return
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 3 {
		t.Fatalf("MergeCtx 在“传入 ctx 不可取消(Done()==nil)且显式提供 cancle、父节点同样不可取消”时，"+
			"仍会启动一个两个 select 分支均为 nil channel 的 goroutine，永久阻塞、永不退出：\n%s", out)
	}
	t.Fatalf("子进程异常退出：%v\n%s", err, out)
}

// TestMergeCtxDropsProvidedCancelWhenCtxNotCancellable 证明 MergeCtx 会丢弃调用方显式
// 传入的 cancle。
//
// 文档约定（见 Ctx.go 中 MergeCtx 的注释）：
//
//	将ctx连接到序列，序列通过调用传入的cancle取消传入的ctx
//	当上级ctxDone时，下级的ctx将取消
//	若某级未传入cancle，则该级ctx不会取消
//
// 即：当某一级传入了 cancle 时，上级 ctx 结束后，序列应当调用该 cancle。但当前实现
// 遇到 `ctx.Done() == nil` 会直接返回父节点，cancle 被静默丢弃：
//
//	if ctx.Done() == nil {
//		return t
//	}
//
// 于是即便调用方显式提供了 cancle（例如该 cancle 用于停止与不可取消 ctx 关联的后台
// 任务），在上级取消后它也永远不会被调用。重构前基于 child 链的实现会沿链逐级调用各
// 节点的 cancle（见提交 58d522d），因此这是重写引入的回归。
//
// 本用例：把“不可取消的 ctx + 显式 cancle”连接到序列，然后取消上游 ctxA，期望该
// cancle 被调用；实际从未调用，从而证明该缺陷。
func TestMergeCtxDropsProvidedCancelWhenCtxNotCancellable(t *testing.T) {
	t.Parallel()

	ctxA, cancelA := context.WithCancel(t.Context())

	// 传入的 ctx 不可取消（Done()==nil），但仍显式提供一个 cancle。
	var cancelBCalled atomic.Bool
	_, cancelB := context.WithCancel(context.Background())
	cancelBFlag := func() {
		cancelBCalled.Store(true)
		cancelB()
	}

	seq := NewMergeCtx()
	a := seq.MergeCtx(ctxA, cancelA)
	a.MergeCtx(context.WithoutCancel(context.Background()), cancelBFlag)

	// 上游取消：按文档约定应调用传入的 cancle。
	cancelA()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if cancelBCalled.Load() {
			return
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatalf("上游 ctxA 已取消，但 MergeCtx 从未调用调用方传入的 cancle：" +
		"ctx.Done()==nil 时直接 return t 丢弃了 cancle（违反 MergeCtx 文档约定）")
}

// TestMergeCtxRootCancellableCtxUselessGoroutine 证明 MergeCtx 在根节点上连接“可取消的
// ctx”时，会为每次合并启动一个永远不会起到作用、却长期存活的 goroutine。
//
// 缺陷根因（见 Ctx.go 中 MergeCtx 的实现）：
//
//	if ctx.Done() == nil {
//		return t // 仅拦截了“传入 ctx 不可取消”的情况
//	}
//	innerCtx, innerCancle := context.WithCancel(ctx)
//	go func() {
//		select {
//		case <-t.ctx.Done(): // 根节点：t.ctx 为 Background，Done() 为 nil，永不触发
//		case <-ctx.Done():   // 传入 ctx 可取消
//		}
//		...
//	}()
//
// 对根节点 t 而言 t.ctx.Done() 恒为 nil，上游永远不会取消；而传入 ctx 一旦取消，由它
// 派生的 innerCtx 也会随之取消。因此该 goroutine 即使醒来，也只会做“再次取消传入 ctx +
// 取消已被取消的 innerCtx”这类无意义操作，真正的取消传播完全由 innerCtx 的派生关系完成，
// 不依赖该 goroutine。
//
// 但由于传入 ctx 是可取消的（Done()!=nil），它不会命中上面的 `ctx.Done()==nil` 早退
// 分支，于是每连接一个这样的节点就多一个 goroutine；只要该 ctx 存活（例如应用级
// context 只在进程退出时取消），这些 goroutine 就会持续累积且无法回收。
//
// 本用例在子进程中，用一个“可取消但本用例期间不取消”的 ctx 连接 N 个根节点，通过
// goroutine 栈转储统计阻塞在 MergeCtx 内的 goroutine 数量；若新增数量达到 N，即判定
// 存在无意义 goroutine 随合并次数累积。
func TestMergeCtxRootCancellableCtxUselessGoroutine(t *testing.T) {
	const envKey = "CTX_MERGE_ROOT_CANCEL_USELESS_CHILD"

	if os.Getenv(envKey) == "1" {
		countMergeCtxGoroutines := func() int {
			buf := make([]byte, 8<<20)
			n := runtime.Stack(buf, true)
			return strings.Count(string(buf[:n]), "(*Mctx).MergeCtx.func")
		}

		// 可取消、但本用例期间不会取消的 ctx（模拟长期存活的 ctx）。
		longLived, cancelLongLived := context.WithCancel(context.Background())
		_ = cancelLongLived

		runtime.GC()
		time.Sleep(time.Millisecond * 50)
		before := countMergeCtxGoroutines()

		const N = 30
		for i := 0; i < N; i++ {
			NewMergeCtx().MergeCtx(longLived)
		}

		runtime.GC()
		time.Sleep(time.Millisecond * 150)
		after := countMergeCtxGoroutines()
		if after-before >= N {
			os.Exit(3)
		}
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestMergeCtxRootCancellableCtxUselessGoroutine$", "-test.count=1")
	cmd.Env = append(os.Environ(), envKey+"=1")
	out, err := cmd.CombinedOutput()
	if err == nil {
		// 子进程未检测到累积，缺陷已不复现。
		return
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 3 {
		t.Fatalf("根节点（t.ctx.Done()==nil）连接可取消 ctx 时，MergeCtx 为每次合并启动了一个"+
			"醒来后无实际作用的 goroutine；该 goroutine 会随合并次数在 ctx 存活期间持续累积：\n%s", out)
	}
	t.Fatalf("子进程异常退出：%v\n%s", err, out)
}

// TestMergeCtxRootCancellableCtxDropsProvidedCancel 证明 MergeCtx 在“根节点上连接可取消的
// ctx”时会静默丢弃调用方显式传入的 cancle。
//
// 缺陷根因（见 Ctx.go 中 MergeCtx 的实现）：
//
//	if done == nil && preDone == nil {
//		return t
//	}
//	if done == nil && (len(cancle) == 0 || cancle[0] == nil) {
//		return t
//	}
//	if preDone == nil {
//		return &Mctx{ctx} // 根节点分支：直接返回持有 ctx 的节点，不启动 goroutine，也丢弃 cancle
//	}
//
// 对根节点（NewMergeCtx，其 t.ctx 为 context.Background()，Done()==nil）而言 preDone 恒为 nil，
// 只要传入的 ctx 可取消（done!=nil），就会走最后一个早退分支：返回 &Mctx{ctx} 且不启动任何
// goroutine。于是调用方显式传入的 cancle 被静默丢弃——即便该 ctx 之后被取消（Done 触发），
// 序列也永远不会调用这个 cancle。
//
// 这与“序列通过调用传入的cancle取消传入的ctx”的约定相悖，也与非根节点下的行为不一致：
// 同样的合并只要发生在一个可取消父节点下（preDone!=nil），MergeCtx 就会启动传播 goroutine，
// 并在节点自身 ctx 被取消时调用 cancle（见对照用例
// TestMergeCtxNonRootCancellableCtxCallsProvidedCancel）。
//
// 本用例在根节点上合并一个可取消的 ctx 并显式提供 cancle，随后取消该 ctx，期望 cancle 被调用；
// 实际从未调用，从而证明该缺陷。
func TestMergeCtxRootCancellableCtxDropsProvidedCancel(t *testing.T) {
	t.Parallel()

	ctxA, cancelA := context.WithCancel(context.Background())
	var cancleCalled atomic.Bool

	seq := NewMergeCtx()
	// 根节点：preDone==nil，走 `return &Mctx{ctx}` 分支，cancle 被丢弃。
	seq.MergeCtx(ctxA, func() { cancleCalled.Store(true) })

	// 取消传入的 ctx：非根节点下 MergeCtx 会调用 cancle；根节点分支不会。
	cancelA()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if cancleCalled.Load() {
			return
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatalf("根节点连接可取消 ctx（带显式 cancle）后 ctx 已取消，但 MergeCtx 从未调用传入的 cancle：" +
		"preDone==nil 分支返回 &Mctx{ctx} 时静默丢弃了 cancle，违反 MergeCtx 文档约定")
}

// TestMergeCtxNonRootCancellableCtxCallsProvidedCancel 作为上述缺陷的对照基线：当同样的合并发生
// 在一个可取消的父节点下（preDone!=nil）时，节点自身 ctx 被取消后，MergeCtx 会调用调用方传入的
// cancle。本用例应通过，用以说明“丢弃 cancle”仅发生在其根节点早退分支，属于根节点特有的回归。
func TestMergeCtxNonRootCancellableCtxCallsProvidedCancel(t *testing.T) {
	t.Parallel()

	parentCtx, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()

	ctxB, cancelB := context.WithCancel(context.Background())
	var cancleCalled atomic.Bool

	seq := NewMergeCtx()
	a := seq.MergeCtx(parentCtx)                          // 根节点 -> &Mctx{parentCtx}
	a.MergeCtx(ctxB, func() { cancleCalled.Store(true) }) // preDone!=nil -> 起 goroutine 监听 ctxB.Done()

	cancelB() // 取消节点自身 ctx

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if cancleCalled.Load() {
			return
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatalf("非根节点下节点自身 ctx 已取消，MergeCtx 却未调用传入的 cancle")
}
