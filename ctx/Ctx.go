package ctx

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	pe "github.com/qydysky/part/errors/v2"
)

// const sleepDru = 100

var (
	ptr       = new(int)
	ErrWaitTo = pe.Action[struct {
		ErrPlanWaitTo pe.Error
		ErrActWaitTo  pe.Error
		M             pe.Method
	}](`ErrWaitTo`)
	ErrNothingWait = errors.New("ErrNothingWait")
	ErrDoneCalled  = errors.New("ErrDoneCalled")
)

type Ctx struct {
	Ctx     context.Context
	planC   *atomic.Int32
	actualC *atomic.Int32
}

// planNum 可以为0 表示无法预知的调用次数，如果在mainDone调用前没有WaitCtx、WithWait时，mainDone将返回ErrNothingWait
//
// done(wait) 是特别的方法，除了常规结束maxctx功能，还会等待所有子一级WaitCtx、WithWait结束。
// 当wait为true时，done总是等待结束。当wait为false或者未传入时，done仅在第一次调用时等待，再次调用返回ErrDoneCalled
//
//	mainCtx, mainDone := WithWait(ctx, 0, time.Second)
//	defer mainDone()// done all child ctx then wait child done() called or after one second
//
//	go func(){
//		ctx1, done1 := WaitCtx(mainCtx)
//		defer done1()
//		do something..
//		<-ctx1.Done() // wait mainDone call
//	}()
func WithWait(sctx context.Context, planNum int32, to ...time.Duration) (dctx context.Context, done func(wait ...bool) error) {
	if ctxp, ok := sctx.Value(ptr).(*Ctx); ok {
		ctxp.actualC.Add(1)
		ctxp.planC.Add(-1)
	}

	ctx := &Ctx{planC: &atomic.Int32{}, actualC: &atomic.Int32{}}
	ctx.Ctx = context.WithValue(sctx, ptr, ctx)
	ctx.planC.Add(planNum)

	var doneWait context.CancelFunc
	dctx, doneWait = context.WithCancel(ctx.Ctx)

	var oncef atomic.Bool
	done = func(wait ...bool) error {
		firstDone := oncef.CompareAndSwap(false, true)
		if (len(wait) == 0 || !wait[0]) && !firstDone {
			return ErrDoneCalled
		}

		doneWait()
		if ctxp, ok := sctx.Value(ptr).(*Ctx); ok && firstDone {
			defer ctxp.actualC.Add(-1)
		}
		if planNum == 0 && ctx.planC.Load() == 0 {
			return ErrNothingWait
		}
		be := time.Now()
		for ctx.planC.Load() > 0 {
			if len(to) > 0 && time.Since(be) > to[0] {
				return ErrWaitTo.ErrPlanWaitTo
			}
			// runtime.Gosched()
			time.Sleep(time.Millisecond)
		}
		for ctx.actualC.Load() > 0 {
			if len(to) > 0 && time.Since(be) > to[0] {
				return ErrWaitTo.ErrActWaitTo
			}
			// runtime.Gosched()
			time.Sleep(time.Millisecond)
		}
		return nil
	}
	return
}

//	go func(){
//		ctx1, done1 := WaitCtx(mainCtx)
//		defer done1()
//		do something..
//		<-ctx1.Done() // wait mainDone call
//	}()
//
// or
// use as a normal context.WithCancel(ctx)
func WaitCtx(ctx context.Context) (dctx context.Context, done func()) {
	dctx1, done1 := context.WithCancel(ctx)
	if ctxp, ok := dctx1.Value(ptr).(*Ctx); ok {
		ctxp.actualC.Add(1)
		ctxp.planC.Add(-1)
	}
	return dctx1, sync.OnceFunc(func() {
		done1()
		if ctxp, ok := dctx1.Value(ptr).(*Ctx); ok {
			ctxp.actualC.Add(-1)
		}
	})
}

func Done(ctx context.Context) bool {
	if ctx == nil {
		return true
	}
	select {
	case <-ctx.Done():
		return true
	default:
	}
	return false
}

// errCtx := pctx.Value[error]{}
//
// cancelC = errCtx.LinkCtx(cancelC)
//
// pctx.PutVal(cancelC, &errCtx, fmt.Errorf("%vs未接收到有效数据", readTO))
//
// err := errCtx.Get()
type Value[T any] struct {
	l    sync.RWMutex
	data T
}

func (t *Value[T]) Get() T {
	t.l.RLock()
	defer t.l.RUnlock()
	return t.data
}

func (t *Value[T]) Set(data T) {
	t.l.Lock()
	defer t.l.Unlock()
	t.data = data
}

func (t *Value[T]) LinkCtx(ctx context.Context) context.Context {
	return context.WithValue(ctx, t, t)
}

func PutVal[T any](ctx context.Context, key *Value[T], v T) {
	if pt, ok := ctx.Value(key).(*Value[T]); ok {
		pt.Set(v)
	}
}

var (
	selfCancel     = "selfCancel"
	ErrNotCarryYet = errors.New("ErrNotCarryYet")
)

func CarryCancel(ctx context.Context, cancelFunc context.CancelFunc) context.Context {
	return context.WithValue(ctx, &selfCancel, cancelFunc)
}

func CallCancel(ctx context.Context) error {
	if pt, ok := ctx.Value(&selfCancel).(context.CancelFunc); ok && pt != nil {
		pt()
	} else {
		return ErrNotCarryYet
	}
	return nil
}

func GenTOCtx(t time.Duration) context.Context {
	return CarryCancel(context.WithTimeout(context.Background(), t))
}

func GenDLCtx(t time.Time) context.Context {
	return CarryCancel(context.WithDeadline(context.Background(), t))
}

type Mctx struct {
	ctx context.Context
}

// 新建ctx序列
func NewMergeCtx() *Mctx {
	return &Mctx{context.Background()}
}

// 将ctx连接到序列，序列通过调用传入的cancle取消传入的ctx
//
// 当上级ctxDone时，下级的ctx将取消
//
// 若某级未传入cancle，则该级ctx不会取消
func (t *Mctx) MergeCtx(ctx context.Context, cancle ...context.CancelFunc) (childCtx *Mctx) {
	var (
		preDone     <-chan struct{} = t.ctx.Done()
		done        <-chan struct{} = ctx.Done()
		validCancle                 = len(cancle) != 0 && cancle[0] != nil
		sign        int             = bool2i(preDone != nil)<<2 | bool2i(done != nil)<<1 | bool2i(validCancle)
	)
	switch sign {
	case 0b100:
		return t
	case 0b101:
		go func() {
			<-preDone
			cancle[0]()
		}()
		return t
	case 0b110:
		innerCtx, innerCancle := context.WithCancel(ctx)
		go func() {
			select {
			case <-preDone:
			case <-done:
			}
			innerCancle()
		}()
		return &Mctx{innerCtx}
	case 0b111:
		innerCtx, innerCancle := context.WithCancel(ctx)
		go func() {
			select {
			case <-preDone:
			case <-done:
			}
			cancle[0]()
			innerCancle()
		}()
		return &Mctx{innerCtx}
	case 0b000:
		return t
	case 0b001:
		return t
	case 0b010:
		return &Mctx{ctx}
	case 0b011:
		go func() {
			<-done
			cancle[0]()
		}()
		return &Mctx{ctx}
	}
	return t
}

func bool2i(b bool) int {
	if b {
		return 1
	} else {
		return 0
	}
}
