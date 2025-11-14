package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// StakingPeriod 枚举定义
type StakingPeriod uint8

const (
	ThirtyDays StakingPeriod = iota
	NinetyDays
	HundredEightyDays
	OneYear
)

// TestConfig 测试配置
type TestConfig struct {
	RPCURL       string
	ContractAddr string
	PrivateKey   string
	TestUser     string
	MtkTokenAddr string
}

// MtkStakingTester 测试器
type MtkStakingTester struct {
	client   *ethclient.Client
	contract *Main
	session  *MainSession
	config   *TestConfig
	auth     *bind.TransactOpts
}

// NewMtkStakingTester 创建测试器
func NewMtkStakingTester(config *TestConfig) (*MtkStakingTester, error) {
	// 连接以太坊节点
	client, err := ethclient.Dial(config.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum node: %v", err)
	}

	// 加载合约
	contractAddr := common.HexToAddress(config.ContractAddr)
	contract, err := NewMain(contractAddr, client)
	if err != nil {
		return nil, fmt.Errorf("failed to load contract: %v", err)
	}

	// 设置交易认证
	privateKey, err := crypto.HexToECDSA(config.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %v", err)
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %v", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactor: %v", err)
	}

	// 创建会话
	session := &MainSession{
		Contract:     contract,
		TransactOpts: *auth,
	}

	return &MtkStakingTester{
		client:   client,
		contract: contract,
		session:  session,
		config:   config,
		auth:     auth,
	}, nil
}

// TestStaking 质押测试
func (t *MtkStakingTester) TestStaking() error {
	fmt.Println("=== 开始质押测试 ===")

	callOpts := &bind.CallOpts{Context: context.Background()}

	// 1. 获取初始余额和总质押量
	initialBalance, err := t.client.BalanceAt(context.Background(), t.auth.From, nil)
	if err != nil {
		return fmt.Errorf("failed to get initial balance: %v", err)
	}
	fmt.Printf("初始余额: %s ETH\n", formatWeiToEther(initialBalance))

	initialTotalStaked, err := t.contract.GetTotalStaked(callOpts)
	if err != nil {
		return fmt.Errorf("failed to get initial total staked: %v", err)
	}
	fmt.Printf("初始总质押量: %s tokens\n", initialTotalStaked.String())

	// 2. 测试不同期限的质押
	testCases := []struct {
		name   string
		amount *big.Int
		period StakingPeriod
	}{
		{"小额5分钟", big.NewInt(1000000000000000000), ThirtyDays}, // 1 token
		//{"中额90天", big.NewInt(5000000000000000000), NinetyDays},         // 5 tokens
		//{"大额180天", big.NewInt(1000000000000000000), HundredEightyDays}, // 10 tokens
		//{"最大额1年", big.NewInt(2000000000000000000), OneYear},            // 20 tokens
	}

	var stakeIds []*big.Int

	for _, tc := range testCases {
		fmt.Printf("\n测试案例: %s\n", tc.name)

		// 质押前获取用户质押数量
		beforeCount, err := t.contract.GetUserStakeCount(callOpts, t.auth.From)
		if err != nil {
			return fmt.Errorf("failed to get user stake count: %v", err)
		}

		// 执行质押
		tx, err := t.session.Stake(tc.amount, uint8(tc.period))
		if err != nil {
			return fmt.Errorf("质押失败: %v", err)
		}

		fmt.Printf("质押交易已发送: %s\n", tx.Hash().Hex())

		// 等待交易确认
		receipt, err := bind.WaitMined(context.Background(), t.client, tx)
		if err != nil {
			return fmt.Errorf("等待交易确认失败: %v", err)
		}

		if receipt.Status == 1 {
			fmt.Printf("✅ 质押成功! 区块: %d, Gas消耗: %d\n",
				receipt.BlockNumber.Uint64(), receipt.GasUsed)
		} else {
			return fmt.Errorf("❌ 质押交易失败")
		}

		// 验证质押后状态
		afterCount, err := t.contract.GetUserStakeCount(callOpts, t.auth.From)
		if err != nil {
			return fmt.Errorf("failed to get user stake count after: %v", err)
		}

		if afterCount.Cmp(beforeCount) <= 0 {
			return fmt.Errorf("质押后质押数量未增加")
		}

		fmt.Printf("✅ 质押数量验证通过: %s -> %s\n", beforeCount.String(), afterCount.String())

		// 获取新创建的stakeId
		activeStakes, err := t.contract.GetUserActiveStakes(callOpts, t.auth.From)
		if err != nil {
			return fmt.Errorf("failed to get active stakes: %v", err)
		}

		if len(activeStakes.StakeIds) > 0 {
			latestStakeId := activeStakes.StakeIds[len(activeStakes.StakeIds)-1]
			stakeIds = append(stakeIds, latestStakeId)
			fmt.Printf("✅ 新质押ID: %s\n", latestStakeId.String())
		}
	}

	// 3. 验证总质押量变化
	finalTotalStaked, err := t.contract.GetTotalStaked(callOpts)
	if err != nil {
		return fmt.Errorf("failed to get final total staked: %v", err)
	}

	fmt.Printf("\n总质押量变化: %s -> %s\n",
		initialTotalStaked.String(), finalTotalStaked.String())

	if finalTotalStaked.Cmp(initialTotalStaked) <= 0 {
		return fmt.Errorf("总质押量未正确增加")
	}

	fmt.Println("✅ 质押测试全部通过!")
	return nil
}

// TestQueries 查询测试
func (t *MtkStakingTester) TestQueries() error {
	fmt.Println("\n=== 开始查询测试 ===")

	callOpts := &bind.CallOpts{Context: context.Background()}
	userAddr := t.auth.From

	// 1. 获取用户所有活跃质押
	activeStakes, err := t.contract.GetUserActiveStakes(callOpts, userAddr)
	if err != nil {
		return fmt.Errorf("failed to get active stakes: %v", err)
	}

	fmt.Printf("用户活跃质押数量: %d\n", len(activeStakes.StakeIds))

	// 2. 验证每个质押信息的准确性
	for i, stakeId := range activeStakes.StakeIds {
		fmt.Printf("\n质押 #%d:\n", i+1)
		fmt.Printf("  ID: %s\n", stakeId.String())
		fmt.Printf("  金额: %s tokens\n", activeStakes.Amounts[i].String())
		fmt.Printf("  开始时间: %s\n", formatTimestamp(activeStakes.StartTimes[i]))
		fmt.Printf("  结束时间: %s\n", formatTimestamp(activeStakes.EndTimes[i]))
		fmt.Printf("  期限: %s\n", getPeriodName(StakingPeriod(activeStakes.Periods[i])))

		// 验证时间计算
		duration := new(big.Int).Sub(activeStakes.EndTimes[i], activeStakes.StartTimes[i])
		expectedDuration := t.getExpectedDuration(StakingPeriod(activeStakes.Periods[i]))

		if duration.Cmp(expectedDuration) != 0 {
			return fmt.Errorf("质押期限计算错误: 期望 %s, 实际 %s",
				expectedDuration.String(), duration.String())
		}
		fmt.Printf("  ✅ 期限验证通过: %s 秒\n", duration.String())

		// 验证收益率计算
		apy, err := t.contract.Apy(callOpts, activeStakes.Periods[i])
		if err != nil {
			return fmt.Errorf("failed to get APY: %v", err)
		}

		// 计算预期收益率 = APY * 期限天数 / 365天
		expectedRewardRate := t.calculateExpectedRewardRate(apy, duration)
		actualRewardRate := activeStakes.RewardRates[i]

		// 允许1%的误差
		tolerance := new(big.Int).Div(expectedRewardRate, big.NewInt(100))
		diff := new(big.Int).Abs(new(big.Int).Sub(expectedRewardRate, actualRewardRate))

		if diff.Cmp(tolerance) > 0 {
			return fmt.Errorf("收益率计算错误: 期望 %s, 实际 %s",
				expectedRewardRate.String(), actualRewardRate.String())
		}
		fmt.Printf("  ✅ 收益率验证通过: %s\n", actualRewardRate.String())
	}

	// 3. 测试stakeId到所有者的映射
	for _, stakeId := range activeStakes.StakeIds {
		owner, err := t.contract.StakeIdToOwner(callOpts, stakeId)
		if err != nil {
			return fmt.Errorf("failed to get stake owner: %v", err)
		}

		if owner != userAddr {
			return fmt.Errorf("stakeId映射错误: 期望 %s, 实际 %s", userAddr.Hex(), owner.Hex())
		}
		fmt.Printf("  ✅ StakeId %s 所有者验证通过: %s\n", stakeId.String(), owner.Hex())
	}

	// 4. 测试单个质押信息查询
	if len(activeStakes.StakeIds) > 0 {
		testStakeId := activeStakes.StakeIds[0]
		stakeInfo, err := t.contract.UserStakes(callOpts, userAddr, big.NewInt(0))
		if err != nil {
			return fmt.Errorf("failed to get stake info: %v", err)
		}

		if stakeInfo.StakeId.Cmp(testStakeId) != 0 {
			return fmt.Errorf("单个质押信息查询错误")
		}
		fmt.Printf("✅ 单个质押信息查询验证通过\n")
	}

	fmt.Println("✅ 查询测试全部通过!")
	return nil
}

// TestWithdrawals 提现测试
func (t *MtkStakingTester) TestWithdrawals() error {
	fmt.Println("\n=== 开始提现测试 ===")

	callOpts := &bind.CallOpts{Context: context.Background()}
	userAddr := t.auth.From

	// 1. 获取用户活跃质押
	activeStakes, err := t.contract.GetUserActiveStakes(callOpts, userAddr)
	if err != nil {
		return fmt.Errorf("failed to get active stakes: %v", err)
	}

	if len(activeStakes.StakeIds) == 0 {
		fmt.Println("⚠️ 没有活跃质押可测试")
		return nil
	}

	// 2. 测试提前提现（应该失败）
	//fmt.Println("\n测试提前提现（应失败）:")
	//firstStakeId := activeStakes.StakeIds[0]
	//
	//_, err = t.session.Withdraw(firstStakeId)
	//if err == nil {
	//	return fmt.Errorf("❌ 提前提现应该失败但成功了")
	//}
	//fmt.Printf("✅ 提前提现正确失败: %v\n", err)

	// 3. 模拟等待质押期满（在实际测试中需要等待或使用测试网的时间旅行）
	fmt.Println("\n⚠️ 注意: 在实际测试中需要等待质押期满或使用测试网的时间旅行功能")

	// 4. 这里可以添加时间旅行逻辑（如果测试网支持）

	firstStakeId := activeStakes.StakeIds[0]

	_, err = t.session.Withdraw(firstStakeId)
	if err != nil {
		return fmt.Errorf("❌ 提前提现应该失败")
	}
	// 或者手动等待质押期满后进行真实提现测试

	fmt.Println("✅ 提现基础测试通过!")
	return nil
}

// TestBoundaryConditions 边界测试
func (t *MtkStakingTester) TestBoundaryConditions() error {
	fmt.Println("\n=== 开始边界测试 ===")

	callOpts := &bind.CallOpts{Context: context.Background()}

	fmt.Println(callOpts)

	// 1. 测试最小质押金额（0金额应该失败）
	fmt.Println("测试最小质押金额:")
	_, err := t.session.Stake(big.NewInt(0), uint8(ThirtyDays))
	if err == nil {
		return fmt.Errorf("❌ 0金额质押应该失败但成功了")
	}
	fmt.Printf("✅ 0金额质押正确失败: %v\n", err)

	// 2. 测试无效质押期限
	fmt.Println("测试无效质押期限:")
	invalidPeriod := uint8(99) // 无效的期限值
	_, err = t.session.Stake(big.NewInt(1000000000000000000), invalidPeriod)
	if err == nil {
		return fmt.Errorf("❌ 无效期限质押应该失败但成功了")
	}
	fmt.Printf("✅ 无效期限质押正确失败: %v\n", err)

	// 3. 测试重复质押相同ID（理论上不会发生，因为ID是随机的）
	fmt.Println("✅ 边界测试通过!")

	return nil
}

// 工具函数
func (t *MtkStakingTester) getExpectedDuration(period StakingPeriod) *big.Int {
	// 这里应该从合约中获取实际的duration值
	// 暂时返回固定值用于测试
	switch period {
	case ThirtyDays:
		return big.NewInt(5 * 60) // 5分钟
	case NinetyDays:
		return big.NewInt(10 * 60) // 10分钟
	case HundredEightyDays:
		return big.NewInt(15 * 60) // 15分钟
	case OneYear:
		return big.NewInt(20 * 60) // 20分钟
	default:
		return big.NewInt(0)
	}
}

func (t *MtkStakingTester) calculateExpectedRewardRate(apy *big.Int, duration *big.Int) *big.Int {
	// 收益率 = APY * 期限秒数 / 一年秒数
	secondsInYear := big.NewInt(365 * 24 * 60 * 60)
	rewardRate := new(big.Int).Div(new(big.Int).Mul(apy, duration), secondsInYear)
	return new(big.Int).Div(rewardRate, big.NewInt(10000)) // 除以10000因为APY放大了100倍
}

func formatWeiToEther(wei *big.Int) string {
	ether := new(big.Float).Quo(new(big.Float).SetInt(wei), big.NewFloat(1e18))
	return ether.Text('f', 6)
}

func formatTimestamp(timestamp *big.Int) string {
	return time.Unix(timestamp.Int64(), 0).Format("2006-01-02 15:04:05")
}

func getPeriodName(period StakingPeriod) string {
	names := []string{"5分钟", "10分钟", "15分钟", "20分钟"}
	if int(period) < len(names) {
		return names[period]
	}
	return "未知期限"
}

// RunAllTests 运行所有测试
func (t *MtkStakingTester) RunAllTests() error {
	tests := []struct {
		name string
		test func() error
	}{
		//{"质押测试", t.TestStaking},
		//{"查询测试", t.TestQueries},
		{"提现测试", t.TestWithdrawals},
		//{"边界测试", t.TestBoundaryConditions},
	}

	for _, tt := range tests {
		fmt.Printf("\n%s\n", strings.Repeat("=", 50))
		if err := tt.test(); err != nil {
			return fmt.Errorf("测试 %s 失败: %v", tt.name, err)
		}
	}

	fmt.Printf("\n%s\n", strings.Repeat("=", 50))
	fmt.Println("🎉 所有测试通过!")
	return nil
}

func main() {
	// 测试配置
	config := &TestConfig{
		RPCURL:       "https://data-seed-prebsc-1-s1.binance.org:8545", // 使用测试网
		ContractAddr: "0xC66B5f2b5d1977166f9a9CDeCE8Dd455A3a1FEc3",
		PrivateKey:   "422d42e9d8acb42a8266389ab3cfb8227eda11bddb7e8b3615f57cd418bd3186",
		TestUser:     "0x9ef5090734440085b2a444A8C2cBc4c1090A7422",
		MtkTokenAddr: "0xfFE5DFB01EeA5A6B2e142ab016648f53211680E1",
	}

	// 创建测试器
	tester, err := NewMtkStakingTester(config)
	if err != nil {
		log.Fatal("创建测试器失败:", err)
	}

	// 运行所有测试
	if err := tester.RunAllTests(); err != nil {
		log.Fatal("测试失败:", err)
	}
}
