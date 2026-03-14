package service

import (
	"context"
	"math/rand"
	"sync"
	"testing"

	"github.com/shopspring/decimal"
)

func TestWalletService_ExtremeConcurrency(t *testing.T) {
	ctx := context.Background()

	var wg sync.WaitGroup
	numWallets := 100 // 测试使用 100 个不同的钱包
	walletIDs := make([]string, numWallets)

	// ==========================================
	// 接口 1: 并发测试 CreateWallet
	// ==========================================
	t.Log(">>> 阶段 1: 并发创建 100 个钱包")
	for i := 0; i < numWallets; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			wallet := CreateWallet(ctx)
			walletIDs[idx] = wallet.ID.String()
		}(i)
	}
	wg.Wait()

	// ==========================================
	// 接口 2 & 3: 并发测试 AddChips 和 GetWallet
	// ==========================================
	t.Log(">>> 阶段 2: 并发执行 5000 次充值与随机读")
	depositsPerWallet := 50
	depositAmount := decimal.NewFromInt(10) // 每次充值 10

	for _, wID := range walletIDs {
		for i := 0; i < depositsPerWallet; i++ {
			wg.Add(1)
			go func(id string) {
				defer wg.Done()
				// 并发写：测试 AddChips
				_, err := AddChips(ctx, id, depositAmount)
				if err != nil {
					t.Errorf("AddChips 失败: %v", err)
				}
				// 并发读：穿插 GetWallet 模拟高并发读写竞争
				if rand.Intn(10) > 5 {
					_, err = GetWallet(ctx, id)
					if err != nil {
						t.Errorf("GetWallet 失败: %v", err)
					}
				}
			}(wID)
		}
	}
	wg.Wait()

	// 阶段 2 校验：此时每个钱包应该有 50 * 10 = 500
	// 100 个钱包系统总资金应该为 50,000
	var totalSystemBalanceBefore decimal.Decimal
	expectedSingleBalance := decimal.NewFromInt(int64(depositsPerWallet * 10))

	for _, wID := range walletIDs {
		w, _ := GetWallet(ctx, wID)
		totalSystemBalanceBefore = totalSystemBalanceBefore.Add(w.Balance)
		if !w.Balance.Equal(expectedSingleBalance) {
			t.Errorf("钱包 %s 初始金额计算错误, 期望 %v, 实际 %v", wID, expectedSingleBalance, w.Balance)
		}
	}

	// ==========================================
	// 接口 4: 极限并发测试 Transfer
	// ==========================================
	t.Log(">>> 阶段 3: 并发执行 10000 次随机交叉转账")
	transferRounds := 10000

	for i := 0; i < transferRounds; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// 随机抽取两个不同的钱包
			fromIdx := rand.Intn(numWallets)
			toIdx := rand.Intn(numWallets)
			for fromIdx == toIdx {
				toIdx = rand.Intn(numWallets)
			}

			fromID := walletIDs[fromIdx]
			toID := walletIDs[toIdx]

			// 每次随机转账 1 ~ 5
			amount := decimal.NewFromInt(int64(rand.Intn(5) + 1))

			// 执行转账 (因为是随机的，可能会遇到余额不足，这种 error 是正常的，直接忽略)
			_ = Transfer(ctx, fromID, toID, amount)

			// 随机调用 GetWallet 模拟真实业务中的状态刷新
			if rand.Intn(10) > 8 {
				_, _ = GetWallet(ctx, fromID)
			}
		}()
	}
	wg.Wait()

	// ==========================================
	// 最终盘点：资金守恒校验
	// ==========================================
	t.Log(">>> 阶段 4: 盘点系统总资金")
	var totalSystemBalanceAfter decimal.Decimal
	for _, wID := range walletIDs {
		w, _ := GetWallet(ctx, wID)
		totalSystemBalanceAfter = totalSystemBalanceAfter.Add(w.Balance)
	}

	// 最严格的断言：经过一万次互相乱转，整个系统的总钱数必须一分不差
	if !totalSystemBalanceBefore.Equal(totalSystemBalanceAfter) {
		t.Errorf("❌ 严重错误：资金不守恒！转账前系统总余额: %v, 转账后: %v",
			totalSystemBalanceBefore, totalSystemBalanceAfter)
	} else {
		t.Logf("✅ 极限并发测试通过！系统初始总资金: %v，历经 %d 次交叉转账后，总资金: %v，完美守恒！",
			totalSystemBalanceBefore, transferRounds, totalSystemBalanceAfter)
	}
}
