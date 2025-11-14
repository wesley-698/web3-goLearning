// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package main

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// MainMetaData contains all meta data concerning the Main contract.
var MainMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_mtkToken\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"apy\",\"inputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumMtkStaking.StakingPeriod\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"durations\",\"inputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumMtkStaking.StakingPeriod\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getTotalStaked\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getUserActiveStakes\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"stakeIds\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"amounts\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"startTimes\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"endTimes\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"rewardRates\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"periods\",\"type\":\"uint8[]\",\"internalType\":\"enumMtkStaking.StakingPeriod[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getUserStakeCount\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"stake\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"period\",\"type\":\"uint8\",\"internalType\":\"enumMtkStaking.StakingPeriod\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"stakeIdToOwner\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"stakingToken\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"userStakes\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"stakeId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"startTime\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"endTime\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"rewardRate\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"isActive\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"period\",\"type\":\"uint8\",\"internalType\":\"enumMtkStaking.StakingPeriod\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdraw\",\"inputs\":[{\"name\":\"stakeId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Staked\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"stakeId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"period\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"enumMtkStaking.StakingPeriod\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Withdrawn\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"stakeId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"principal\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"reward\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"totalAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false}]",
}

// MainABI is the input ABI used to generate the binding from.
// Deprecated: Use MainMetaData.ABI instead.
var MainABI = MainMetaData.ABI

// Main is an auto generated Go binding around an Ethereum contract.
type Main struct {
	MainCaller     // Read-only binding to the contract
	MainTransactor // Write-only binding to the contract
	MainFilterer   // Log filterer for contract events
}

// MainCaller is an auto generated read-only Go binding around an Ethereum contract.
type MainCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MainTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MainTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MainFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MainFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MainSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MainSession struct {
	Contract     *Main             // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MainCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MainCallerSession struct {
	Contract *MainCaller   // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// MainTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MainTransactorSession struct {
	Contract     *MainTransactor   // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MainRaw is an auto generated low-level Go binding around an Ethereum contract.
type MainRaw struct {
	Contract *Main // Generic contract binding to access the raw methods on
}

// MainCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MainCallerRaw struct {
	Contract *MainCaller // Generic read-only contract binding to access the raw methods on
}

// MainTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MainTransactorRaw struct {
	Contract *MainTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMain creates a new instance of Main, bound to a specific deployed contract.
func NewMain(address common.Address, backend bind.ContractBackend) (*Main, error) {
	contract, err := bindMain(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Main{MainCaller: MainCaller{contract: contract}, MainTransactor: MainTransactor{contract: contract}, MainFilterer: MainFilterer{contract: contract}}, nil
}

// NewMainCaller creates a new read-only instance of Main, bound to a specific deployed contract.
func NewMainCaller(address common.Address, caller bind.ContractCaller) (*MainCaller, error) {
	contract, err := bindMain(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MainCaller{contract: contract}, nil
}

// NewMainTransactor creates a new write-only instance of Main, bound to a specific deployed contract.
func NewMainTransactor(address common.Address, transactor bind.ContractTransactor) (*MainTransactor, error) {
	contract, err := bindMain(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MainTransactor{contract: contract}, nil
}

// NewMainFilterer creates a new log filterer instance of Main, bound to a specific deployed contract.
func NewMainFilterer(address common.Address, filterer bind.ContractFilterer) (*MainFilterer, error) {
	contract, err := bindMain(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MainFilterer{contract: contract}, nil
}

// bindMain binds a generic wrapper to an already deployed contract.
func bindMain(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MainMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Main *MainRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Main.Contract.MainCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Main *MainRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Main.Contract.MainTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Main *MainRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Main.Contract.MainTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Main *MainCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Main.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Main *MainTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Main.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Main *MainTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Main.Contract.contract.Transact(opts, method, params...)
}

// Apy is a free data retrieval call binding the contract method 0x1f1accb2.
//
// Solidity: function apy(uint8 ) view returns(uint256)
func (_Main *MainCaller) Apy(opts *bind.CallOpts, arg0 uint8) (*big.Int, error) {
	var out []interface{}
	err := _Main.contract.Call(opts, &out, "apy", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Apy is a free data retrieval call binding the contract method 0x1f1accb2.
//
// Solidity: function apy(uint8 ) view returns(uint256)
func (_Main *MainSession) Apy(arg0 uint8) (*big.Int, error) {
	return _Main.Contract.Apy(&_Main.CallOpts, arg0)
}

// Apy is a free data retrieval call binding the contract method 0x1f1accb2.
//
// Solidity: function apy(uint8 ) view returns(uint256)
func (_Main *MainCallerSession) Apy(arg0 uint8) (*big.Int, error) {
	return _Main.Contract.Apy(&_Main.CallOpts, arg0)
}

// Durations is a free data retrieval call binding the contract method 0x0ae355d3.
//
// Solidity: function durations(uint8 ) view returns(uint256)
func (_Main *MainCaller) Durations(opts *bind.CallOpts, arg0 uint8) (*big.Int, error) {
	var out []interface{}
	err := _Main.contract.Call(opts, &out, "durations", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Durations is a free data retrieval call binding the contract method 0x0ae355d3.
//
// Solidity: function durations(uint8 ) view returns(uint256)
func (_Main *MainSession) Durations(arg0 uint8) (*big.Int, error) {
	return _Main.Contract.Durations(&_Main.CallOpts, arg0)
}

// Durations is a free data retrieval call binding the contract method 0x0ae355d3.
//
// Solidity: function durations(uint8 ) view returns(uint256)
func (_Main *MainCallerSession) Durations(arg0 uint8) (*big.Int, error) {
	return _Main.Contract.Durations(&_Main.CallOpts, arg0)
}

// GetTotalStaked is a free data retrieval call binding the contract method 0x0917e776.
//
// Solidity: function getTotalStaked() view returns(uint256)
func (_Main *MainCaller) GetTotalStaked(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Main.contract.Call(opts, &out, "getTotalStaked")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalStaked is a free data retrieval call binding the contract method 0x0917e776.
//
// Solidity: function getTotalStaked() view returns(uint256)
func (_Main *MainSession) GetTotalStaked() (*big.Int, error) {
	return _Main.Contract.GetTotalStaked(&_Main.CallOpts)
}

// GetTotalStaked is a free data retrieval call binding the contract method 0x0917e776.
//
// Solidity: function getTotalStaked() view returns(uint256)
func (_Main *MainCallerSession) GetTotalStaked() (*big.Int, error) {
	return _Main.Contract.GetTotalStaked(&_Main.CallOpts)
}

// GetUserActiveStakes is a free data retrieval call binding the contract method 0xa262ab35.
//
// Solidity: function getUserActiveStakes(address user) view returns(uint256[] stakeIds, uint256[] amounts, uint256[] startTimes, uint256[] endTimes, uint256[] rewardRates, uint8[] periods)
func (_Main *MainCaller) GetUserActiveStakes(opts *bind.CallOpts, user common.Address) (struct {
	StakeIds    []*big.Int
	Amounts     []*big.Int
	StartTimes  []*big.Int
	EndTimes    []*big.Int
	RewardRates []*big.Int
	Periods     []uint8
}, error) {
	var out []interface{}
	err := _Main.contract.Call(opts, &out, "getUserActiveStakes", user)

	outstruct := new(struct {
		StakeIds    []*big.Int
		Amounts     []*big.Int
		StartTimes  []*big.Int
		EndTimes    []*big.Int
		RewardRates []*big.Int
		Periods     []uint8
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.StakeIds = *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)
	outstruct.Amounts = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)
	outstruct.StartTimes = *abi.ConvertType(out[2], new([]*big.Int)).(*[]*big.Int)
	outstruct.EndTimes = *abi.ConvertType(out[3], new([]*big.Int)).(*[]*big.Int)
	outstruct.RewardRates = *abi.ConvertType(out[4], new([]*big.Int)).(*[]*big.Int)
	outstruct.Periods = *abi.ConvertType(out[5], new([]uint8)).(*[]uint8)

	return *outstruct, err

}

// GetUserActiveStakes is a free data retrieval call binding the contract method 0xa262ab35.
//
// Solidity: function getUserActiveStakes(address user) view returns(uint256[] stakeIds, uint256[] amounts, uint256[] startTimes, uint256[] endTimes, uint256[] rewardRates, uint8[] periods)
func (_Main *MainSession) GetUserActiveStakes(user common.Address) (struct {
	StakeIds    []*big.Int
	Amounts     []*big.Int
	StartTimes  []*big.Int
	EndTimes    []*big.Int
	RewardRates []*big.Int
	Periods     []uint8
}, error) {
	return _Main.Contract.GetUserActiveStakes(&_Main.CallOpts, user)
}

// GetUserActiveStakes is a free data retrieval call binding the contract method 0xa262ab35.
//
// Solidity: function getUserActiveStakes(address user) view returns(uint256[] stakeIds, uint256[] amounts, uint256[] startTimes, uint256[] endTimes, uint256[] rewardRates, uint8[] periods)
func (_Main *MainCallerSession) GetUserActiveStakes(user common.Address) (struct {
	StakeIds    []*big.Int
	Amounts     []*big.Int
	StartTimes  []*big.Int
	EndTimes    []*big.Int
	RewardRates []*big.Int
	Periods     []uint8
}, error) {
	return _Main.Contract.GetUserActiveStakes(&_Main.CallOpts, user)
}

// GetUserStakeCount is a free data retrieval call binding the contract method 0x1b545a17.
//
// Solidity: function getUserStakeCount(address user) view returns(uint256)
func (_Main *MainCaller) GetUserStakeCount(opts *bind.CallOpts, user common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Main.contract.Call(opts, &out, "getUserStakeCount", user)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetUserStakeCount is a free data retrieval call binding the contract method 0x1b545a17.
//
// Solidity: function getUserStakeCount(address user) view returns(uint256)
func (_Main *MainSession) GetUserStakeCount(user common.Address) (*big.Int, error) {
	return _Main.Contract.GetUserStakeCount(&_Main.CallOpts, user)
}

// GetUserStakeCount is a free data retrieval call binding the contract method 0x1b545a17.
//
// Solidity: function getUserStakeCount(address user) view returns(uint256)
func (_Main *MainCallerSession) GetUserStakeCount(user common.Address) (*big.Int, error) {
	return _Main.Contract.GetUserStakeCount(&_Main.CallOpts, user)
}

// StakeIdToOwner is a free data retrieval call binding the contract method 0x3f9d8950.
//
// Solidity: function stakeIdToOwner(uint256 ) view returns(address)
func (_Main *MainCaller) StakeIdToOwner(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _Main.contract.Call(opts, &out, "stakeIdToOwner", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StakeIdToOwner is a free data retrieval call binding the contract method 0x3f9d8950.
//
// Solidity: function stakeIdToOwner(uint256 ) view returns(address)
func (_Main *MainSession) StakeIdToOwner(arg0 *big.Int) (common.Address, error) {
	return _Main.Contract.StakeIdToOwner(&_Main.CallOpts, arg0)
}

// StakeIdToOwner is a free data retrieval call binding the contract method 0x3f9d8950.
//
// Solidity: function stakeIdToOwner(uint256 ) view returns(address)
func (_Main *MainCallerSession) StakeIdToOwner(arg0 *big.Int) (common.Address, error) {
	return _Main.Contract.StakeIdToOwner(&_Main.CallOpts, arg0)
}

// StakingToken is a free data retrieval call binding the contract method 0x72f702f3.
//
// Solidity: function stakingToken() view returns(address)
func (_Main *MainCaller) StakingToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Main.contract.Call(opts, &out, "stakingToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StakingToken is a free data retrieval call binding the contract method 0x72f702f3.
//
// Solidity: function stakingToken() view returns(address)
func (_Main *MainSession) StakingToken() (common.Address, error) {
	return _Main.Contract.StakingToken(&_Main.CallOpts)
}

// StakingToken is a free data retrieval call binding the contract method 0x72f702f3.
//
// Solidity: function stakingToken() view returns(address)
func (_Main *MainCallerSession) StakingToken() (common.Address, error) {
	return _Main.Contract.StakingToken(&_Main.CallOpts)
}

// UserStakes is a free data retrieval call binding the contract method 0xb5d5b5fa.
//
// Solidity: function userStakes(address , uint256 ) view returns(uint256 stakeId, uint256 amount, uint256 startTime, uint256 endTime, uint256 rewardRate, bool isActive, uint8 period)
func (_Main *MainCaller) UserStakes(opts *bind.CallOpts, arg0 common.Address, arg1 *big.Int) (struct {
	StakeId    *big.Int
	Amount     *big.Int
	StartTime  *big.Int
	EndTime    *big.Int
	RewardRate *big.Int
	IsActive   bool
	Period     uint8
}, error) {
	var out []interface{}
	err := _Main.contract.Call(opts, &out, "userStakes", arg0, arg1)

	outstruct := new(struct {
		StakeId    *big.Int
		Amount     *big.Int
		StartTime  *big.Int
		EndTime    *big.Int
		RewardRate *big.Int
		IsActive   bool
		Period     uint8
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.StakeId = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Amount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.StartTime = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.EndTime = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.RewardRate = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.IsActive = *abi.ConvertType(out[5], new(bool)).(*bool)
	outstruct.Period = *abi.ConvertType(out[6], new(uint8)).(*uint8)

	return *outstruct, err

}

// UserStakes is a free data retrieval call binding the contract method 0xb5d5b5fa.
//
// Solidity: function userStakes(address , uint256 ) view returns(uint256 stakeId, uint256 amount, uint256 startTime, uint256 endTime, uint256 rewardRate, bool isActive, uint8 period)
func (_Main *MainSession) UserStakes(arg0 common.Address, arg1 *big.Int) (struct {
	StakeId    *big.Int
	Amount     *big.Int
	StartTime  *big.Int
	EndTime    *big.Int
	RewardRate *big.Int
	IsActive   bool
	Period     uint8
}, error) {
	return _Main.Contract.UserStakes(&_Main.CallOpts, arg0, arg1)
}

// UserStakes is a free data retrieval call binding the contract method 0xb5d5b5fa.
//
// Solidity: function userStakes(address , uint256 ) view returns(uint256 stakeId, uint256 amount, uint256 startTime, uint256 endTime, uint256 rewardRate, bool isActive, uint8 period)
func (_Main *MainCallerSession) UserStakes(arg0 common.Address, arg1 *big.Int) (struct {
	StakeId    *big.Int
	Amount     *big.Int
	StartTime  *big.Int
	EndTime    *big.Int
	RewardRate *big.Int
	IsActive   bool
	Period     uint8
}, error) {
	return _Main.Contract.UserStakes(&_Main.CallOpts, arg0, arg1)
}

// Stake is a paid mutator transaction binding the contract method 0x10087fb1.
//
// Solidity: function stake(uint256 amount, uint8 period) returns()
func (_Main *MainTransactor) Stake(opts *bind.TransactOpts, amount *big.Int, period uint8) (*types.Transaction, error) {
	return _Main.contract.Transact(opts, "stake", amount, period)
}

// Stake is a paid mutator transaction binding the contract method 0x10087fb1.
//
// Solidity: function stake(uint256 amount, uint8 period) returns()
func (_Main *MainSession) Stake(amount *big.Int, period uint8) (*types.Transaction, error) {
	return _Main.Contract.Stake(&_Main.TransactOpts, amount, period)
}

// Stake is a paid mutator transaction binding the contract method 0x10087fb1.
//
// Solidity: function stake(uint256 amount, uint8 period) returns()
func (_Main *MainTransactorSession) Stake(amount *big.Int, period uint8) (*types.Transaction, error) {
	return _Main.Contract.Stake(&_Main.TransactOpts, amount, period)
}

// Withdraw is a paid mutator transaction binding the contract method 0x2e1a7d4d.
//
// Solidity: function withdraw(uint256 stakeId) returns()
func (_Main *MainTransactor) Withdraw(opts *bind.TransactOpts, stakeId *big.Int) (*types.Transaction, error) {
	return _Main.contract.Transact(opts, "withdraw", stakeId)
}

// Withdraw is a paid mutator transaction binding the contract method 0x2e1a7d4d.
//
// Solidity: function withdraw(uint256 stakeId) returns()
func (_Main *MainSession) Withdraw(stakeId *big.Int) (*types.Transaction, error) {
	return _Main.Contract.Withdraw(&_Main.TransactOpts, stakeId)
}

// Withdraw is a paid mutator transaction binding the contract method 0x2e1a7d4d.
//
// Solidity: function withdraw(uint256 stakeId) returns()
func (_Main *MainTransactorSession) Withdraw(stakeId *big.Int) (*types.Transaction, error) {
	return _Main.Contract.Withdraw(&_Main.TransactOpts, stakeId)
}

// MainStakedIterator is returned from FilterStaked and is used to iterate over the raw logs and unpacked data for Staked events raised by the Main contract.
type MainStakedIterator struct {
	Event *MainStaked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MainStakedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainStaked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MainStaked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MainStakedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainStakedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainStaked represents a Staked event raised by the Main contract.
type MainStaked struct {
	User      common.Address
	StakeId   *big.Int
	Amount    *big.Int
	Period    uint8
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStaked is a free log retrieval operation binding the contract event 0xcc10169be2ad544347561e230939849af48d1714c052d7fe247d12f3decb4896.
//
// Solidity: event Staked(address indexed user, uint256 stakeId, uint256 amount, uint8 period, uint256 timestamp)
func (_Main *MainFilterer) FilterStaked(opts *bind.FilterOpts, user []common.Address) (*MainStakedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Main.contract.FilterLogs(opts, "Staked", userRule)
	if err != nil {
		return nil, err
	}
	return &MainStakedIterator{contract: _Main.contract, event: "Staked", logs: logs, sub: sub}, nil
}

// WatchStaked is a free log subscription operation binding the contract event 0xcc10169be2ad544347561e230939849af48d1714c052d7fe247d12f3decb4896.
//
// Solidity: event Staked(address indexed user, uint256 stakeId, uint256 amount, uint8 period, uint256 timestamp)
func (_Main *MainFilterer) WatchStaked(opts *bind.WatchOpts, sink chan<- *MainStaked, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Main.contract.WatchLogs(opts, "Staked", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainStaked)
				if err := _Main.contract.UnpackLog(event, "Staked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStaked is a log parse operation binding the contract event 0xcc10169be2ad544347561e230939849af48d1714c052d7fe247d12f3decb4896.
//
// Solidity: event Staked(address indexed user, uint256 stakeId, uint256 amount, uint8 period, uint256 timestamp)
func (_Main *MainFilterer) ParseStaked(log types.Log) (*MainStaked, error) {
	event := new(MainStaked)
	if err := _Main.contract.UnpackLog(event, "Staked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MainWithdrawnIterator is returned from FilterWithdrawn and is used to iterate over the raw logs and unpacked data for Withdrawn events raised by the Main contract.
type MainWithdrawnIterator struct {
	Event *MainWithdrawn // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MainWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MainWithdrawn)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MainWithdrawn)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MainWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MainWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MainWithdrawn represents a Withdrawn event raised by the Main contract.
type MainWithdrawn struct {
	User        common.Address
	StakeId     *big.Int
	Principal   *big.Int
	Reward      *big.Int
	TotalAmount *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterWithdrawn is a free log retrieval operation binding the contract event 0x94ffd6b85c71b847775c89ef6496b93cee961bdc6ff827fd117f174f06f745ae.
//
// Solidity: event Withdrawn(address indexed user, uint256 stakeId, uint256 principal, uint256 reward, uint256 totalAmount)
func (_Main *MainFilterer) FilterWithdrawn(opts *bind.FilterOpts, user []common.Address) (*MainWithdrawnIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Main.contract.FilterLogs(opts, "Withdrawn", userRule)
	if err != nil {
		return nil, err
	}
	return &MainWithdrawnIterator{contract: _Main.contract, event: "Withdrawn", logs: logs, sub: sub}, nil
}

// WatchWithdrawn is a free log subscription operation binding the contract event 0x94ffd6b85c71b847775c89ef6496b93cee961bdc6ff827fd117f174f06f745ae.
//
// Solidity: event Withdrawn(address indexed user, uint256 stakeId, uint256 principal, uint256 reward, uint256 totalAmount)
func (_Main *MainFilterer) WatchWithdrawn(opts *bind.WatchOpts, sink chan<- *MainWithdrawn, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Main.contract.WatchLogs(opts, "Withdrawn", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MainWithdrawn)
				if err := _Main.contract.UnpackLog(event, "Withdrawn", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWithdrawn is a log parse operation binding the contract event 0x94ffd6b85c71b847775c89ef6496b93cee961bdc6ff827fd117f174f06f745ae.
//
// Solidity: event Withdrawn(address indexed user, uint256 stakeId, uint256 principal, uint256 reward, uint256 totalAmount)
func (_Main *MainFilterer) ParseWithdrawn(log types.Log) (*MainWithdrawn, error) {
	event := new(MainWithdrawn)
	if err := _Main.contract.UnpackLog(event, "Withdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
