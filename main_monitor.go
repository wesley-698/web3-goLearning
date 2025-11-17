package main

import (
	"context"   // 用于控制请求的上下文（超时、取消等）
	"fmt"       // 格式化输入输出
	"log"       // 日志记录
	"math/big"  // 大数运算，处理以太坊中的数值
	"os"        // 操作系统功能（如信号处理）
	"os/signal" // 系统信号处理
	"strings"   // 字符串操作
	"time"      // 时间相关功能

	// 以太坊相关包
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// 定义事件日志结构

// StakedEvent 质押事件结构体
type StakedEvent struct {
	User      common.Address // 质押用户地址
	StakeId   *big.Int       // 质押ID
	Amount    *big.Int       // 质押金额
	Period    uint8          // 质押周期
	Timestamp *big.Int       // 时间戳
}

// WithdrawnEvent 提取事件结构体
type WithdrawnEvent struct {
	User        common.Address // 提取用户地址
	StakeId     *big.Int       // 质押ID
	Principal   *big.Int       // 本金金额
	Reward      *big.Int       // 奖励金额
	TotalAmount *big.Int       // 总金额（本金+奖励）
}

const (
	// BSC_TESTNET_RPC  BSC测试网RPC端点地址
	//BSC_TESTNET_RPC  = "https://data-seed-prebsc-2-s3.binance.org:8545"
	BSC_TESTNET_RPC = "https://bsc-testnet.publicnode.com" // 使用公共节点
	// STAKING_CONTRACT 质押合约地址
	STAKING_CONTRACT = "0xC66B5f2b5d1977166f9a9CDeCE8Dd455A3a1FEc3"
	// POLLING_INTERVAL 轮询间隔时间
	POLLING_INTERVAL = 10 * time.Second
	// STAKING_ABI 质押合约的ABI定义（JSON格式）
	STAKING_ABI = `[
        {
            "type": "constructor",  // 构造函数
            "inputs": [
                {
                    "name": "_mtkToken",  // 参数名
                    "type": "address",    // 参数类型
                    "internalType": "contract IERC20"  // 内部类型
                }
            ],
            "stateMutability": "nonpayable"  // 不可支付
        },
        {
            "type": "function",    // 函数定义
            "name": "apy",         // 函数名：年化收益率
            "inputs": [
                {
                    "name": "",
                    "type": "uint8",
                    "internalType": "enum MtkStaking.StakingPeriod"  // 质押周期枚举
                }
            ],
            "outputs": [
                {
                    "name": "",
                    "type": "uint256",  // 返回值类型
                    "internalType": "uint256"
                }
            ],
            "stateMutability": "view"  // 视图函数（只读）
        },
        {
            "type": "function",
            "name": "durations",  // 函数名：持续时间
            "inputs": [
                {
                    "name": "",
                    "type": "uint8",
                    "internalType": "enum MtkStaking.StakingPeriod"
                }
            ],
            "outputs": [
                {
                    "name": "",
                    "type": "uint256",
                    "internalType": "uint256"
                }
            ],
            "stateMutability": "view"
        },
        {
            "type": "function",
            "name": "getTotalStaked",  // 获取总质押量
            "inputs": [],  // 无参数
            "outputs": [
                {
                    "name": "",
                    "type": "uint256",
                    "internalType": "uint256"
                }
            ],
            "stateMutability": "view"
        },
        {
            "type": "function",
            "name": "getUserActiveStakes",  // 获取用户活跃质押
            "inputs": [
                {
                    "name": "user",  // 用户地址参数
                    "type": "address",
                    "internalType": "address"
                }
            ],
            "outputs": [  // 返回多个数组
                {
                    "name": "stakeIds",     // 质押ID数组
                    "type": "uint256[]",
                    "internalType": "uint256[]"
                },
                {
                    "name": "amounts",      // 金额数组
                    "type": "uint256[]",
                    "internalType": "uint256[]"
                },
                {
                    "name": "startTimes",   // 开始时间数组
                    "type": "uint256[]",
                    "internalType": "uint256[]"
                },
                {
                    "name": "endTimes",     // 结束时间数组
                    "type": "uint256[]",
                    "internalType": "uint256[]"
                },
                {
                    "name": "rewardRates",  // 奖励率数组
                    "type": "uint256[]",
                    "internalType": "uint256[]"
                },
                {
                    "name": "periods",      // 周期数组
                    "type": "uint8[]",
                    "internalType": "enum MtkStaking.StakingPeriod[]"
                }
            ],
            "stateMutability": "view"
        },
        {
            "type": "function",
            "name": "getUserStakeCount",  // 获取用户质押数量
            "inputs": [
                {
                    "name": "user",
                    "type": "address",
                    "internalType": "address"
                }
            ],
            "outputs": [
                {
                    "name": "",
                    "type": "uint256",
                    "internalType": "uint256"
                }
            ],
            "stateMutability": "view"
        },
        {
            "type": "function",
            "name": "stake",  // 质押函数
            "inputs": [
                {
                    "name": "amount",  // 质押金额
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "period",  // 质押周期
                    "type": "uint8",
                    "internalType": "enum MtkStaking.StakingPeriod"
                }
            ],
            "outputs": [],  // 无返回值
            "stateMutability": "nonpayable"  // 改变状态
        },
        {
            "type": "function",
            "name": "stakeIdToOwner",  // 质押ID到拥有者映射
            "inputs": [
                {
                    "name": "",
                    "type": "uint256",
                    "internalType": "uint256"
                }
            ],
            "outputs": [
                {
                    "name": "",
                    "type": "address",
                    "internalType": "address"
                }
            ],
            "stateMutability": "view"
        },
        {
            "type": "function",
            "name": "stakingToken",  // 质押代币地址
            "inputs": [],
            "outputs": [
                {
                    "name": "",
                    "type": "address",
                    "internalType": "contract IERC20"
                }
            ],
            "stateMutability": "view"
        },
        {
            "type": "function",
            "name": "userStakes",  // 用户质押记录
            "inputs": [
                {
                    "name": "",  // 用户地址（映射键）
                    "type": "address",
                    "internalType": "address"
                },
                {
                    "name": "",  // 索引（映射键）
                    "type": "uint256",
                    "internalType": "uint256"
                }
            ],
            "outputs": [
                {
                    "name": "stakeId",    // 质押ID
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "amount",     // 金额
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "startTime",  // 开始时间
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "endTime",    // 结束时间
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "rewardRate", // 奖励率
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "isActive",   // 是否活跃
                    "type": "bool",
                    "internalType": "bool"
                },
                {
                    "name": "period",     // 周期
                    "type": "uint8",
                    "internalType": "enum MtkStaking.StakingPeriod"
                }
            ],
            "stateMutability": "view"
        },
        {
            "type": "function",
            "name": "withdraw",  // 提取函数
            "inputs": [
                {
                    "name": "stakeId",  // 质押ID
                    "type": "uint256",
                    "internalType": "uint256"
                }
            ],
            "outputs": [],
            "stateMutability": "nonpayable"
        },
        {
            "type": "event",     // 事件定义
            "name": "Staked",    // 质押事件
            "inputs": [
                {
                    "name": "user",      // 用户地址（索引）
                    "type": "address",
                    "indexed": true,     // 可索引
                    "internalType": "address"
                },
                {
                    "name": "stakeId",   // 质押ID
                    "type": "uint256",
                    "indexed": false,    // 不可索引
                    "internalType": "uint256"
                },
                {
                    "name": "amount",    // 金额
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                },
                {
                    "name": "period",    // 周期
                    "type": "uint8",
                    "indexed": false,
                    "internalType": "enum MtkStaking.StakingPeriod"
                },
                {
                    "name": "timestamp", // 时间戳
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                }
            ],
            "anonymous": false  // 非匿名事件
        },
        {
            "type": "event",
            "name": "Withdrawn",  // 提取事件
            "inputs": [
                {
                    "name": "user",        // 用户地址（索引）
                    "type": "address",
                    "indexed": true,
                    "internalType": "address"
                },
                {
                    "name": "stakeId",     // 质押ID
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                },
                {
                    "name": "principal",   // 本金
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                },
                {
                    "name": "reward",      // 奖励
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                },
                {
                    "name": "totalAmount", // 总金额
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                }
            ],
            "anonymous": false
        }
    ]`
)

var (
	// lastProcessedBlock 最后处理的区块号
	lastProcessedBlock uint64
)

// main_bak 主函数（备份版本，实际应该命名为main）
func main_bak() {
	// 连接客户端
	client, err := ethclient.Dial(BSC_TESTNET_RPC) // 创建到BSC测试网的连接
	if err != nil {
		log.Fatal("连接失败: ", err) // 连接失败时终止程序
	}
	defer client.Close() // 确保程序退出时关闭连接

	// 解析合约ABI
	contractAbi, err := abi.JSON(strings.NewReader(STAKING_ABI)) // 从字符串解析ABI
	if err != nil {
		log.Fatal("ABI解析失败: ", err) // 解析失败时终止程序
	}

	// 合约地址
	contractAddress := common.HexToAddress(STAKING_CONTRACT) // 将十六进制地址转换为Address类型

	// 获取当前区块高度作为起始点
	header, err := client.HeaderByNumber(context.Background(), nil) // 获取最新区块头
	if err != nil {
		log.Fatal("获取区块高度失败: ", err)
	}
	lastProcessedBlock = header.Number.Uint64() // 转换为uint64类型

	fmt.Printf("开始监听，当前区块高度: %d\n", lastProcessedBlock) // 打印开始信息

	// 先查询历史事件
	queryHistoricalEvents(client, contractAddress, contractAbi)

	// 然后开始轮询新事件
	go pollNewEvents(client, contractAddress, contractAbi) // 在新的goroutine中运行轮询

	// 等待中断信号
	sigCh := make(chan os.Signal, 1)   // 创建信号通道
	signal.Notify(sigCh, os.Interrupt) // 注册中断信号监听
	<-sigCh                            // 阻塞等待中断信号
	fmt.Println("\n正在停止监听...")   // 收到信号后打印停止信息
}

// queryHistoricalEvents 查询历史事件
func queryHistoricalEvents(client *ethclient.Client, contractAddress common.Address, contractAbi abi.ABI) {
	// 查询最近1000个区块
	fromBlock := big.NewInt(0).SetUint64(lastProcessedBlock - 1000) // 起始区块：当前区块-1000
	toBlock := big.NewInt(0).SetUint64(lastProcessedBlock)          // 结束区块：当前区块

	// 创建过滤查询
	query := ethereum.FilterQuery{
		FromBlock: fromBlock,                         // 起始区块号
		ToBlock:   toBlock,                           // 结束区块号
		Addresses: []common.Address{contractAddress}, // 要监听的合约地址列表
	}

	// 过滤日志
	logs, err := client.FilterLogs(context.Background(), query) // 执行过滤查询
	if err != nil {
		log.Printf("过滤日志失败: %v", err) // 记录错误但不终止程序
		return
	}

	fmt.Printf("查询到 %d 条历史事件日志\n", len(logs)) // 打印查询到的日志数量

	// 处理日志
	for _, vLog := range logs { // 遍历所有日志
		processLog(vLog, contractAbi, true) // 处理每条日志，标记为历史事件
	}
}

// pollNewEvents 轮询新事件
func pollNewEvents(client *ethclient.Client, contractAddress common.Address, contractAbi abi.ABI) {
	ticker := time.NewTicker(POLLING_INTERVAL) // 创建定时器，按指定间隔触发
	defer ticker.Stop()                        // 函数退出时停止定时器

	for { // 无限循环
		select { // 多路选择
		case <-ticker.C: // 定时器触发
			// 获取最新区块高度
			header, err := client.HeaderByNumber(context.Background(), nil) // 获取最新区块
			if err != nil {
				log.Printf("获取区块高度失败: %v", err) // 记录错误，继续下次轮询
				continue
			}

			currentBlock := header.Number.Uint64() // 当前最新区块号

			// 如果有新区块
			if currentBlock > lastProcessedBlock {
				fromBlock := big.NewInt(0).SetUint64(lastProcessedBlock + 1) // 起始区块：最后处理区块+1
				toBlock := big.NewInt(0).SetUint64(currentBlock)             // 结束区块：当前最新区块

				// 创建过滤查询
				query := ethereum.FilterQuery{
					FromBlock: fromBlock,
					ToBlock:   toBlock,
					Addresses: []common.Address{contractAddress},
				}

				// 过滤新日志
				logs, err := client.FilterLogs(context.Background(), query)
				if err != nil {
					log.Printf("过滤日志失败: %v", err) // 记录错误，继续下次轮询
					continue
				}

				if len(logs) > 0 { // 如果有新日志
					fmt.Printf("发现 %d 条新事件日志 (区块 %d - %d)\n", len(logs), fromBlock.Uint64(), toBlock.Uint64())

					for _, vLog := range logs { // 遍历新日志
						processLog(vLog, contractAbi, false) // 处理每条日志，标记为新事件
					}
				}

				lastProcessedBlock = currentBlock // 更新最后处理的区块号
			}
		}
	}
}

// processLog 处理日志事件
func processLog(vLog types.Log, contractAbi abi.ABI, isHistorical bool) {
	prefix := "历史" // 默认前缀为历史事件
	if !isHistorical {
		prefix = "新" // 如果是新事件，前缀为"新"
	}

	// 解析Staked事件
	if len(vLog.Topics) > 0 && vLog.Topics[0] == contractAbi.Events["Staked"].ID {
		// 检查日志主题是否匹配Staked事件签名
		var event StakedEvent                                               // 创建事件结构体实例
		err := contractAbi.UnpackIntoInterface(&event, "Staked", vLog.Data) // 解析日志数据到结构体
		if err != nil {
			log.Printf("解析Staked事件失败: %v", err) // 记录解析错误
			return
		}
		event.User = common.BytesToAddress(vLog.Topics[1].Bytes()) // 从主题中提取用户地址

		// 将wei单位转换为BNB单位（除以10^18）
		amountEth := new(big.Float).Quo(new(big.Float).SetInt(event.Amount), big.NewFloat(1e18))

		if isHistorical {
			// 历史事件格式
			fmt.Printf("%s质押事件: 用户 %s 质押了 %s BNB (区块: %d)\n",
				prefix, event.User.Hex(), amountEth.String(), vLog.BlockNumber)
		} else {
			// 新事件格式（带表情和交易哈希）
			fmt.Printf("🟢 %s质押事件: 用户 %s 质押了 %s BNB (交易: %s)\n",
				prefix, event.User.Hex(), amountEth.String(), vLog.TxHash.Hex())
		}
	}

	// 解析Withdrawn事件
	if len(vLog.Topics) > 0 && vLog.Topics[0] == contractAbi.Events["Withdrawn"].ID {
		// 检查日志主题是否匹配Withdrawn事件签名
		var event WithdrawnEvent
		err := contractAbi.UnpackIntoInterface(&event, "Withdrawn", vLog.Data)
		if err != nil {
			log.Printf("解析Withdrawn事件失败: %v", err)
			return
		}
		event.User = common.BytesToAddress(vLog.Topics[1].Bytes()) // 从主题中提取用户地址

		// 转换金额单位
		principalEth := new(big.Float).Quo(new(big.Float).SetInt(event.Principal), big.NewFloat(1e18))
		rewardEth := new(big.Float).Quo(new(big.Float).SetInt(event.Reward), big.NewFloat(1e18))

		if isHistorical {
			// 历史事件格式
			fmt.Printf("%s提取事件: 用户 %s 提取了 %s BNB, 收益 %s BNB (区块: %d)\n",
				prefix, event.User.Hex(), principalEth.String(), rewardEth.String(), vLog.BlockNumber)
		} else {
			// 新事件格式（带表情和交易哈希）
			fmt.Printf("🔴 %s提取事件: 用户 %s 提取了 %s BNB, 收益 %s BNB (交易: %s)\n",
				prefix, event.User.Hex(), principalEth.String(), rewardEth.String(), vLog.TxHash.Hex())
		}
	}
}
