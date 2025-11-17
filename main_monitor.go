package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// 定义事件日志结构
type StakedEvent struct {
	User      common.Address
	StakeId   *big.Int
	Amount    *big.Int
	Period    uint8
	Timestamp *big.Int
}

type WithdrawnEvent struct {
	User        common.Address
	StakeId     *big.Int
	Principal   *big.Int
	Reward      *big.Int
	TotalAmount *big.Int
}

const (
	//BSC_TESTNET_RPC  = "https://data-seed-prebsc-2-s3.binance.org:8545"
	BSC_TESTNET_RPC  = "https://bsc-testnet.publicnode.com"
	STAKING_CONTRACT = "0xC66B5f2b5d1977166f9a9CDeCE8Dd455A3a1FEc3" // 替换为实际合约地址
	POLLING_INTERVAL = 10 * time.Second                             // 轮询间隔
	STAKING_ABI      = `[
        {
            "type": "constructor",
            "inputs": [
                {
                    "name": "_mtkToken",
                    "type": "address",
                    "internalType": "contract IERC20"
                }
            ],
            "stateMutability": "nonpayable"
        },
        {
            "type": "function",
            "name": "apy",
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
            "name": "durations",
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
            "name": "getTotalStaked",
            "inputs": [],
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
            "name": "getUserActiveStakes",
            "inputs": [
                {
                    "name": "user",
                    "type": "address",
                    "internalType": "address"
                }
            ],
            "outputs": [
                {
                    "name": "stakeIds",
                    "type": "uint256[]",
                    "internalType": "uint256[]"
                },
                {
                    "name": "amounts",
                    "type": "uint256[]",
                    "internalType": "uint256[]"
                },
                {
                    "name": "startTimes",
                    "type": "uint256[]",
                    "internalType": "uint256[]"
                },
                {
                    "name": "endTimes",
                    "type": "uint256[]",
                    "internalType": "uint256[]"
                },
                {
                    "name": "rewardRates",
                    "type": "uint256[]",
                    "internalType": "uint256[]"
                },
                {
                    "name": "periods",
                    "type": "uint8[]",
                    "internalType": "enum MtkStaking.StakingPeriod[]"
                }
            ],
            "stateMutability": "view"
        },
        {
            "type": "function",
            "name": "getUserStakeCount",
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
            "name": "stake",
            "inputs": [
                {
                    "name": "amount",
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "period",
                    "type": "uint8",
                    "internalType": "enum MtkStaking.StakingPeriod"
                }
            ],
            "outputs": [],
            "stateMutability": "nonpayable"
        },
        {
            "type": "function",
            "name": "stakeIdToOwner",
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
            "name": "stakingToken",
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
            "name": "userStakes",
            "inputs": [
                {
                    "name": "",
                    "type": "address",
                    "internalType": "address"
                },
                {
                    "name": "",
                    "type": "uint256",
                    "internalType": "uint256"
                }
            ],
            "outputs": [
                {
                    "name": "stakeId",
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "amount",
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "startTime",
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "endTime",
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "rewardRate",
                    "type": "uint256",
                    "internalType": "uint256"
                },
                {
                    "name": "isActive",
                    "type": "bool",
                    "internalType": "bool"
                },
                {
                    "name": "period",
                    "type": "uint8",
                    "internalType": "enum MtkStaking.StakingPeriod"
                }
            ],
            "stateMutability": "view"
        },
        {
            "type": "function",
            "name": "withdraw",
            "inputs": [
                {
                    "name": "stakeId",
                    "type": "uint256",
                    "internalType": "uint256"
                }
            ],
            "outputs": [],
            "stateMutability": "nonpayable"
        },
        {
            "type": "event",
            "name": "Staked",
            "inputs": [
                {
                    "name": "user",
                    "type": "address",
                    "indexed": true,
                    "internalType": "address"
                },
                {
                    "name": "stakeId",
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                },
                {
                    "name": "amount",
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                },
                {
                    "name": "period",
                    "type": "uint8",
                    "indexed": false,
                    "internalType": "enum MtkStaking.StakingPeriod"
                },
                {
                    "name": "timestamp",
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                }
            ],
            "anonymous": false
        },
        {
            "type": "event",
            "name": "Withdrawn",
            "inputs": [
                {
                    "name": "user",
                    "type": "address",
                    "indexed": true,
                    "internalType": "address"
                },
                {
                    "name": "stakeId",
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                },
                {
                    "name": "principal",
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                },
                {
                    "name": "reward",
                    "type": "uint256",
                    "indexed": false,
                    "internalType": "uint256"
                },
                {
                    "name": "totalAmount",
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
	lastProcessedBlock uint64
)

func main_bak() {
	// 连接客户端
	client, err := ethclient.Dial(BSC_TESTNET_RPC)
	if err != nil {
		log.Fatal("连接失败: ", err)
	}
	defer client.Close()

	// 解析合约ABI
	contractAbi, err := abi.JSON(strings.NewReader(STAKING_ABI))
	if err != nil {
		log.Fatal("ABI解析失败: ", err)
	}

	// 合约地址
	contractAddress := common.HexToAddress(STAKING_CONTRACT)

	// 获取当前区块高度作为起始点
	header, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatal("获取区块高度失败: ", err)
	}
	lastProcessedBlock = header.Number.Uint64()

	fmt.Printf("开始监听，当前区块高度: %d\n", lastProcessedBlock)

	// 先查询历史事件
	queryHistoricalEvents(client, contractAddress, contractAbi)

	// 然后开始轮询新事件
	go pollNewEvents(client, contractAddress, contractAbi)

	// 等待中断信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	<-sigCh
	fmt.Println("\n正在停止监听...")
}

// 查询历史事件
func queryHistoricalEvents(client *ethclient.Client, contractAddress common.Address, contractAbi abi.ABI) {
	// 查询最近1000个区块
	fromBlock := big.NewInt(0).SetUint64(lastProcessedBlock - 1000)
	toBlock := big.NewInt(0).SetUint64(lastProcessedBlock)

	query := ethereum.FilterQuery{
		FromBlock: fromBlock,
		ToBlock:   toBlock,
		Addresses: []common.Address{contractAddress},
	}

	logs, err := client.FilterLogs(context.Background(), query)
	if err != nil {
		log.Printf("过滤日志失败: %v", err)
		return
	}

	fmt.Printf("查询到 %d 条历史事件日志\n", len(logs))

	// 处理日志
	for _, vLog := range logs {
		processLog(vLog, contractAbi, true)
	}
}

// 轮询新事件
func pollNewEvents(client *ethclient.Client, contractAddress common.Address, contractAbi abi.ABI) {
	ticker := time.NewTicker(POLLING_INTERVAL)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// 获取最新区块高度
			header, err := client.HeaderByNumber(context.Background(), nil)
			if err != nil {
				log.Printf("获取区块高度失败: %v", err)
				continue
			}

			currentBlock := header.Number.Uint64()

			// 如果有新区块
			if currentBlock > lastProcessedBlock {
				fromBlock := big.NewInt(0).SetUint64(lastProcessedBlock + 1)
				toBlock := big.NewInt(0).SetUint64(currentBlock)

				query := ethereum.FilterQuery{
					FromBlock: fromBlock,
					ToBlock:   toBlock,
					Addresses: []common.Address{contractAddress},
				}

				logs, err := client.FilterLogs(context.Background(), query)
				if err != nil {
					log.Printf("过滤日志失败: %v", err)
					continue
				}

				if len(logs) > 0 {
					fmt.Printf("发现 %d 条新事件日志 (区块 %d - %d)\n", len(logs), fromBlock.Uint64(), toBlock.Uint64())

					for _, vLog := range logs {
						processLog(vLog, contractAbi, false)
					}
				}

				lastProcessedBlock = currentBlock
			}
		}
	}
}

// 处理日志事件
func processLog(vLog types.Log, contractAbi abi.ABI, isHistorical bool) {
	prefix := "历史"
	if !isHistorical {
		prefix = "新"
	}

	// 解析Staked事件
	if len(vLog.Topics) > 0 && vLog.Topics[0] == contractAbi.Events["Staked"].ID {
		var event StakedEvent
		err := contractAbi.UnpackIntoInterface(&event, "Staked", vLog.Data)
		if err != nil {
			log.Printf("解析Staked事件失败: %v", err)
			return
		}
		event.User = common.BytesToAddress(vLog.Topics[1].Bytes())

		amountEth := new(big.Float).Quo(new(big.Float).SetInt(event.Amount), big.NewFloat(1e18))

		if isHistorical {
			fmt.Printf("%s质押事件: 用户 %s 质押了 %s BNB (区块: %d)\n",
				prefix, event.User.Hex(), amountEth.String(), vLog.BlockNumber)
		} else {
			fmt.Printf("🟢 %s质押事件: 用户 %s 质押了 %s BNB (交易: %s)\n",
				prefix, event.User.Hex(), amountEth.String(), vLog.TxHash.Hex())
		}
	}

	// 解析Withdrawn事件
	if len(vLog.Topics) > 0 && vLog.Topics[0] == contractAbi.Events["Withdrawn"].ID {
		var event WithdrawnEvent
		err := contractAbi.UnpackIntoInterface(&event, "Withdrawn", vLog.Data)
		if err != nil {
			log.Printf("解析Withdrawn事件失败: %v", err)
			return
		}
		event.User = common.BytesToAddress(vLog.Topics[1].Bytes())

		principalEth := new(big.Float).Quo(new(big.Float).SetInt(event.Principal), big.NewFloat(1e18))
		rewardEth := new(big.Float).Quo(new(big.Float).SetInt(event.Reward), big.NewFloat(1e18))

		if isHistorical {
			fmt.Printf("%s提取事件: 用户 %s 提取了 %s BNB, 收益 %s BNB (区块: %d)\n",
				prefix, event.User.Hex(), principalEth.String(), rewardEth.String(), vLog.BlockNumber)
		} else {
			fmt.Printf("🔴 %s提取事件: 用户 %s 提取了 %s BNB, 收益 %s BNB (交易: %s)\n",
				prefix, event.User.Hex(), principalEth.String(), rewardEth.String(), vLog.TxHash.Hex())
		}
	}
}
