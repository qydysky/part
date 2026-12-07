package part

import (
	"sync"
	"testing"
	"time"
)

func Test_Ac_1(t *testing.T) {
	var access Access
	t.Parallel()
	go func() {
		if access.In() {
			defer access.Out()
		}
	}()
	go access.Off()
}

func Test_Ac_2(t *testing.T) {
	var access Access
	t.Parallel()
	go func() {
		if access.In() {
			defer access.Out()
			time.Sleep(time.Second)
		}
	}()
	access.Off()
}

func Test_Ac_3(t *testing.T) {
	var access Access
	t.Parallel()
	if access.In() {
		go func() {
			defer access.Out()
			time.Sleep(time.Second)
		}()
	}
	access.Off()
}

func Test_Ac_4(t *testing.T) {
	var access Access
	t.Parallel()
	if access.In() {
	}
	access.OutAndOff()
}

func Test_Ac_5(t *testing.T) {
	var access Access
	t.Parallel()
	if access.In() {
	}
	access.Out()
	if !access.In() {
		t.Fatal()
	}
	access.Out()
	access.Off()
}

// Test_Ac_RaceStress 用真实并发反复触发 In()/Off() 竞态。
// 一旦出现 "In() 与 Off() 均返回、但 IsOff() 仍为 false"，
// 即证明状态机卡死缺陷在真实调用下可被触发。
func Test_Ac_RaceStress(t *testing.T) {
	const n = 10000
	for i := 0; i < n; i++ {
		var access Access
		var wg sync.WaitGroup
		wg.Add(2)
		start := make(chan struct{})
		go func() {
			defer wg.Done()
			<-start
			if access.In() {
				access.Out()
			}
		}()
		go func() {
			defer wg.Done()
			<-start
			access.Off()
		}()
		close(start)
		wg.Wait()
		if !access.IsOff() {
			t.Fatalf("第 %d 次迭代触发竞态: In/Off 均结束，但 state=%#b，IsOff()=false（状态卡死）", i, access.state.Load())
		}
	}
}

// Test_Ac_IsOff_should_flip_right_after_Off 证明 IsOff() 的语义缺陷。
//
// IsOff() 的文档是"是否不再允许新申请"，而 Off() 的文档是"不再允许新申请"。
// 一旦调用 Off()，In() 就会拒绝新的申请（返回 false）。
// 因此 IsOff() 此时就应当立即返回 true，
// 而不应等到所有在途申请 Out() 排空（state 变成 0b11）后才返回 true。
//
// 修复前 IsOff() 检查的是 0b01（"已排空"位），
// 在仍有一个在途申请时 Off() 不会把状态推进到 0b11，
// 于是"新申请已被拒绝"但 IsOff() 仍为 false —— 二者矛盾，即 bug。
// 修复后（检查 0b10 位）本用例通过。
func Test_Ac_IsOff_should_flip_right_after_Off(t *testing.T) {
	t.Parallel()

	var access Access

	// 持有一个在途申请，使 count>0，避免 Off() 直接推进到 0b11 掩盖问题
	if !access.In() {
		t.Fatal("首次 In() 应返回 true")
	}

	// 关闭：不再允许新申请
	access.Off()

	// Off() 之后，新申请必须被拒绝（印证"不再允许新申请"已成立）
	if access.In() {
		t.Fatal("Off() 之后 In() 必须返回 false（不再允许新申请）")
	}

	// 关键断言：按 IsOff() 的文档语义，此时应为 true
	if !access.IsOff() {
		t.Fatalf("bug: Off() 后新申请已被拒绝，但 IsOff()=false（应为 true），state=%#b",
			access.state.Load())
	}

	// 收尾
	access.Out()
}

// Test_Ac_IsOff_should_flip_right_after_OutAndOff 与上一条同理：
//
// OutAndOff() 的文档是"执行结束退出并不再允许新申请"。
// 当存在多个并发在途申请时，OutAndOff() 之后虽然还有别的申请在执行
// （count>0、state 仍为 0b10），但"不再允许新申请"已经成立，
// IsOff() 也应立即返回 true。
func Test_Ac_IsOff_should_flip_right_after_OutAndOff(t *testing.T) {
	t.Parallel()

	var access Access

	// 两个并发在途申请
	if !access.In() {
		t.Fatal("In() #1 应返回 true")
	}
	if !access.In() {
		t.Fatal("In() #2 应返回 true")
	}

	// 结束一个并关闭
	access.OutAndOff()

	// 此时仍有 1 个在途申请，但已不再允许新申请
	if access.In() {
		t.Fatal("OutAndOff() 之后 In() 必须返回 false（不再允许新申请）")
	}
	if !access.IsOff() {
		t.Fatalf("bug: OutAndOff() 后新申请已被拒绝，但 IsOff()=false（应为 true），state=%#b",
			access.state.Load())
	}

	// 收尾
	access.Out()
}
