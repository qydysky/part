package ctx

import (
	"context"
	"errors"
	"testing"
	"time"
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
	if !errors.Is(done(), ErrWaitTo) {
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

func TestMain18(t *testing.T) {
	t.Parallel()

	ctx1, cancle1 := context.WithCancel(t.Context())

	ctx2, cancle2 := context.WithCancel(t.Context())
	a := NewMergeCtx()

	a.MergeCtx(ctx1, cancle1).MergeCtx(ctx2, cancle2)
	go cancle1()
	go cancle2()

	// time.AfterFunc(time.Second, func() {
	// 	go cancle1()
	// 	go cancle2()
	// })

	<-a.LastCtx().Done()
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

// TestContextKeyCollision 用于证明 Ctx.go 中的 bug。
//
// Ctx.go 使用 `ptr = new(struct{})` 作为 context 的私有 key。在 Go 中，所有
// 零大小类型（struct{}）的指针通常指向同一个地址（runtime.zerobase），因此
// ptr 并不是一个唯一的 key，会与任何其他使用零大小指针作为 context key 的
// 代码发生冲突。这违背了“使用私有 key 以避免冲突”的初衷。
//
// 本用例在发生冲突的运行时上会失败，从而证明该 bug 存在。
func TestContextKeyCollision(t *testing.T) {
	t.Parallel()

	// 模拟其他库/中间件使用自己的零大小指针作为 key 存放数据。
	base := context.WithValue(context.Background(), new(struct{}), "another package")

	// 期望：ctx 包私有的 ptr 是唯一 key，取不到其他代码存放的值。
	// 实际：零大小指针会落到同一地址（runtime.zerobase）导致冲突，
	// 这里会取到 "another package"。
	v := base.Value(ptr)
	if v == nil {
		t.Skip("当前运行时零大小 key 未发生冲突，无法复现该缺陷")
	}
	t.Fatalf("ctx 包私有 key `ptr = new(struct{})` 与其他零大小 key 冲突：期望 nil，实际取到 %#v", v)
}

// TestWaitBrokenByContextKeyCollision 从功能层面证明同一个 bug：当 context 被
// 中间件用另一个零大小 key 包裹后，WaitCtx 注册的等待者会被 ctx 包“看不见”，
// 导致 WithWait 的 done 错误地返回 ErrNothingWait（明明存在等待者）。
func TestWaitBrokenByContextKeyCollision(t *testing.T) {
	t.Parallel()

	// 仅在零大小 key 确实会冲突的运行时上复现（gc 运行时即如此）。
	if context.WithValue(context.Background(), new(struct{}), true).Value(ptr) == nil {
		t.Skip("当前运行时零大小 key 未发生冲突，无法复现该缺陷")
	}

	mainCtx, mainDone := WithWait(context.Background(), 0, time.Second)

	// 中间件用另一个零大小 key 包裹 context。
	wrapped := context.WithValue(mainCtx, new(struct{}), "middleware")

	// 在包裹后的 context 上创建一个等待者。
	childCtx, childDone := WaitCtx(wrapped)
	go func() {
		<-childCtx.Done()
		childDone()
	}()

	// 已存在等待者，done 不应返回 ErrNothingWait；未修复时会错误返回。
	if err := mainDone(); errors.Is(err, ErrNothingWait) {
		t.Fatalf("存在 WaitCtx 等待者时，WithWait 的 done 却返回了 ErrNothingWait：零大小 context key 冲突导致等待者未被记录")
	}
}
