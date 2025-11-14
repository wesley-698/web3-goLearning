// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import "@openzeppelin/contracts/token/ERC20/IERC20.sol";

contract MtkStaking {
    // 枚举质押期限
    enum StakingPeriod { ThirtyDays, NinetyDays, HundredEightyDays, OneYear }

    // 定义质押订单结构体
    struct Stake {
        uint256 stakeId;            // 唯一随机ID
        uint256 amount;             // 质押数量
        uint256 startTime;          // 质押开始时间
        uint256 endTime;            // 质押结束时间
        uint256 rewardRate;         // 收益率（根据期限计算）
        bool isActive;              // 订单是否有效
        StakingPeriod period;        // 质押期限
    }

    IERC20 public stakingToken;      // 质押代币合约

    mapping(address => Stake[]) public userStakes;               // 用户的所有质押订单
    mapping(uint256 => address) public stakeIdToOwner;          // 质押ID到所有者的映射
    mapping(StakingPeriod => uint256) public apy;               // 不同期限对应的年化收益率
    mapping(StakingPeriod => uint256) public durations;         // 不同期限对应的秒数
    uint256 private nonce;                                      // 用于生成随机ID

    event Staked(
        address indexed user,
        uint256 stakeId,
        uint256 amount,
        StakingPeriod period,
        uint256 timestamp
    );

    event Withdrawn(
        address indexed user,
        uint256 stakeId,
        uint256 principal,
        uint256 reward,
        uint256 totalAmount
    );

    constructor(IERC20 _mtkToken) {
        stakingToken = _mtkToken;

        // 初始化不同期限的持续时间（测试环境用分钟）
        durations[StakingPeriod.ThirtyDays] = 5 minutes;    // 5分钟代替30天
        durations[StakingPeriod.NinetyDays] = 10 minutes;   // 10分钟代替90天
        durations[StakingPeriod.HundredEightyDays] = 15 minutes; // 15分钟代替180天
        durations[StakingPeriod.OneYear] = 20 minutes;     // 20分钟代替365天

        // 初始化不同期限的年化收益率（放大100倍，避免小数）
        apy[StakingPeriod.ThirtyDays] = 1000;   // 10% 年化
        apy[StakingPeriod.NinetyDays] = 1500;   // 15% 年化
        apy[StakingPeriod.HundredEightyDays] = 1800; // 18% 年化
        apy[StakingPeriod.OneYear] = 2000;      // 20% 年化
    }

    // 质押函数
    function stake(uint256 amount, StakingPeriod period) external {
        require(amount > 0, "Amount must be greater than zero");
        require(stakingToken.transferFrom(msg.sender, address(this), amount), "Transfer failed");

        uint256 duration = durations[period];
        // 计算实际收益率 = APY * 期限天数 / 365天
        uint256 rate = (apy[period] * duration) / (365 days);

        uint256 stakeId = _generateStakeId();

        Stake memory newStake = Stake({
            stakeId: stakeId,
            amount: amount,
            startTime: block.timestamp,
            endTime: block.timestamp + duration,
            rewardRate: rate,
            isActive: true,
            period: period
        });

        userStakes[msg.sender].push(newStake);
        stakeIdToOwner[stakeId] = msg.sender;

        emit Staked(msg.sender, stakeId, amount, period, block.timestamp);
    }

    // 生成唯一的质押ID
    function _generateStakeId() internal returns (uint256) {
        return uint256(keccak256(abi.encodePacked(block.timestamp, msg.sender, nonce++)));
    }

    // 提现函数
    function withdraw(uint256 stakeId) external {
        require(stakeIdToOwner[stakeId] == msg.sender, "Not the owner of this stake");

        (Stake storage stk, uint256 stakeIndex) = _getStakeById(msg.sender, stakeId);

        require(stk.isActive, "Stake is not active");
        require(block.timestamp >= stk.endTime, "Staking period is not over");

        stk.isActive = false;

        // 计算奖励 = 本金 * 收益率 / 10000 (因为APY放大了100倍)
        uint256 reward = (stk.amount * stk.rewardRate) / 10000;
        uint256 totalAmount = stk.amount + reward;

        // 将质押的代币和收益转移给用户
        require(stakingToken.transfer(msg.sender, totalAmount), "Transfer failed");

        emit Withdrawn(msg.sender, stakeId, stk.amount, reward, totalAmount);
    }

    // 根据ID获取质押信息
    function _getStakeById(address user, uint256 stakeId) internal view returns (Stake storage, uint256) {
        for (uint256 i = 0; i < userStakes[user].length; i++) {
            if (userStakes[user][i].stakeId == stakeId) {
                return (userStakes[user][i], i);
            }
        }
        revert("Stake not found");
    }

    // 获取用户所有活跃的质押
    // function getUserActiveStakes(address user) external view returns (Stake[] memory) {
    //     uint256 activeCount = 0;
    //     for (uint256 i = 0; i < userStakes[user].length; i++) {
    //         if (userStakes[user][i].isActive) {
    //             activeCount++;
    //         }
    //     }

    //     Stake[] memory activeStakes = new Stake[](activeCount);
    //     uint256 index = 0;
    //     for (uint256 i = 0; i < userStakes[user].length; i++) {
    //         if (userStakes[user][i].isActive) {
    //             activeStakes[index] = userStakes[user][i];
    //             index++;
    //         }
    //     }

    //     return activeStakes;
    // }

    // 获取用户所有活跃的质押 - 拆分结构体为多个数组返回
    function getUserActiveStakes(address user) external view returns (
        uint256[] memory stakeIds,
        uint256[] memory amounts,
        uint256[] memory startTimes,
        uint256[] memory endTimes,
        uint256[] memory rewardRates,
        StakingPeriod[] memory periods
    ) {
        uint256 activeCount = 0;
        // 先计算活跃质押的数量
        for (uint256 i = 0; i < userStakes[user].length; i++) {
            if (userStakes[user][i].isActive) {
                activeCount++;
            }
        }

        // 初始化数组
        stakeIds = new uint256[](activeCount);
        amounts = new uint256[](activeCount);
        startTimes = new uint256[](activeCount);
        endTimes = new uint256[](activeCount);
        rewardRates = new uint256[](activeCount);
        periods = new StakingPeriod[](activeCount);

        // 填充数据
        uint256 index = 0;
        for (uint256 i = 0; i < userStakes[user].length; i++) {
            if (userStakes[user][i].isActive) {
                Stake memory stk = userStakes[user][i];
                stakeIds[index] = stk.stakeId;
                amounts[index] = stk.amount;
                startTimes[index] = stk.startTime;
                endTimes[index] = stk.endTime;
                rewardRates[index] = stk.rewardRate;
                periods[index] = stk.period;
                index++;
            }
        }
    }


    // 获取用户质押总数
    function getUserStakeCount(address user) external view returns (uint256) {
        return userStakes[user].length;
    }

    // 获取合约中的总质押量
    function getTotalStaked() external view returns (uint256) {
        return stakingToken.balanceOf(address(this));
    }
}