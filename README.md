# Penney's Game Strategy Analysis

由沃尔特·彭尼提出的彭尼游戏, 向我们展示了数学如何迷惑人们的直觉. 本项目针对彭尼游戏核心奥秘中的第二条: 后手方第一位必须选择先手方第二位取反, 提出质疑.

>[!info] Penney's Game 彭尼游戏
>1. 两名玩家各自选择一个长度为 3 的硬币序列(H=正面, T=反面)
>2. 不断抛掷硬币, 直到某个玩家的序列出现在连续结果中
>3. 先出现序列的玩家获胜

## 技术栈

- **语言**: Go 1.25.0
- **依赖**:
  - `github.com/pkg/errors` - 错误处理与堆栈跟踪
  - `github.com/golang-cz/devslog` - 结构化日志

## 快速开始

### 环境要求

- Go 1.25.0 或更高版本

### 安装依赖

```bash
go mod download
```

### 运行实验

```bash
go run internal/main.go
```

程序将运行 100,000 轮模拟实验, 对比 8 种先手策略下的两种后手应对方案, 并输出格式化的实验报告.

---

# Question

## Core Strategy

彭尼游戏是个巧妙的后手必胜游戏, 只要后手按照一定的策略, 他在这场游戏中的胜率能远远高于先手.

>[!warn] 核心策略
>假定先手方选择了 $A\ B\ C$
>后手方选择的 $D\ E\ F$ 只需遵守以下契约: 
>1. 末二位恰为先手方的首二位( $E = A, F = B$ )
>2. 首位选择先手方的第二位取反( $D = \neg B$ )

策略1很易于理解: 假想这个场景不是在抛硬币, 而是两个人一起观察一个TH序列
突然间, 双方同时发现序列中有个子序列$B\ C$, 意味着很有可能有人会胜利
此时, 双方都在赌一个“1/2”:

- 先手方: 赌后一个是 $C$
- 后手方: 赌前一个是 $\neg B$

然而, 后手方的后缀序列具有天然优势: 在真实的抛硬币情景下, 如果这个子序列同时满足双方的胜利条件, 即 $\neg B\ A\ B\ C$ , 那么正在赌前一个硬币的后手方此时获胜.
也就是说, 这是一个寄生关系: 先手方想要获胜, 必须先通过后手方的“检查点”, 如果后手方检查成功, 那么先手就算运气再好也无法战胜.

我们举两个例子观察

## Example1

先手: $H\ H\ H$
后手: $T\ H\ H$

这是个非常巧妙的例子: 先手方想要获胜, 那么必须整个序列前三个恰为$HHH$, 否则他再无机会取胜.
因为, 后续一旦出现 $H\ H\ H$ , 必为 $T\ H\ H\ H$ 的子序列, 此时后手已经获胜了.

$Proof\ of\ contradiction:$
假设找到了序列中的第一个 $H\ H$
假设前一个不是$T$, 即是$H$, 那么, 找到的这个 $H\ H$ 就不再是第一个了
假设失败, 所以前一个必然为$T$

此时后手方的获胜的概率为: $7/8$

## Example2

先手: $H\ T\ H$
后手: $H\ H\ T$

此时, Example1中的证明并不成立, 也就是说, 遵循策略1可以提升后手的胜率, 但策略2在此时已经无法直接观察得出有效

## Point out

那么, 策略2真的能改善后手胜率吗? 如果可以, 在哪些情况下能改善? 有多大程度的改善? 

---

# Analysis

由于抛硬币游戏, 每次事件只有正反两种情况, 所以不遵循策略2的后手即为$B\ A\ B$
实验思路是: 使用程序模拟两种不同的后手, 观察后手胜率是否有显著差异

---

# Program Design

## 项目结构

```
penneys_game/
├── internal/
│   ├── logger/                    # 日志工具
│   │   └── error_attr.go          # 错误属性处理器
│   ├── penneys/                   # 核心游戏逻辑
│   │   ├── penney_round.go        # 单局游戏实现
│   │   ├── bulk_runner.go         # 批量运行器
│   │   ├── strategy_comparator.go # 策略对比器
│   │   ├── experiment_runner.go   # 实验编排器
│   │   ├── win_rate_comparison.go # 胜率对比数据结构
│   │   └── *_test.go              # 单元测试
│   └── main.go                    # 程序入口
├── go.mod                         # 模块定义
├── go.sum                         # 依赖校验和
└── README.md                      # 项目文档
```

## 架构设计

### 核心组件

#### `PenneyRound` - 单局游戏模拟器

**职责**: 模拟一局彭尼游戏

**接口**:
- `NewPenneyRound(firstMover, secondMover string) *PenneyRound` - 创建游戏实例
- `IsWin() (bool, error)` - 执行游戏, 返回后手是否获胜

**实现细节**:
- 使用滑动窗口维护最近 3 次抛硬币结果
- 每次抛硬币后检查是否匹配任一玩家的序列
- 使用随机数生成器模拟硬币抛掷

#### `BulkRunner` - 批量运行器

**职责**: 运行大量游戏并统计胜率

**接口**:
- `NewBulkRunner(firstMover, secondMover string, rounds int) *BulkRunner` - 创建批量运行器
- `GetWinRate() (float64, error)` - 执行所有局数, 返回后手胜率

#### `StrategyComparator` - 策略对比器

**职责**: 对比两种后手策略的效果

**接口**:
- `NewStrategyComparator(firstMover string, rounds int) *StrategyComparator` - 创建对比器
- `ControlGroup() (WinRateComparison, error)` - 计算对照组(遵循策略2)的胜率
- `ExperimentGroup() (WinRateComparison, error)` - 计算实验组(不遵循策略2)的胜率

**策略生成逻辑**:
- **对照组**: 遵循完整策略 - 首位取反先手第二位, 末二位为先手首二位
  - 例: 先手 `HHH` → 后手 `THH` (T = ¬H, HH = HH)
- **实验组**: 仅遵循策略1 - 首位不取反, 末二位为先手首二位
  - 例: 先手 `HHH` → 后手 `HHH` (H = H, HH = HH)

#### `ExperimentRunner` - 实验编排器

**职责**: 编排完整实验流程

**接口**:
- `NewExperimentRunner(rounds int) *ExperimentRunner` - 创建实验运行器
- `Experiment() ([]WinRateComparison, []error)` - 对所有 8 种先手策略运行对比实验
- `FormatResult(result []WinRateComparison) (string, error)` - 格式化实验结果为表格

**实验覆盖**: HHH, HHT, HTH, THH, HTT, THT, TTH, TTT

#### `WinRateComparison` - 胜率对比数据

**字段**:
- `FirstMover` - 先手序列
- `ControlGroup` - 对照组后手序列
- `ControlGroupRate` - 对照组胜率
- `ExperimentGroup` - 实验组后手序列
- `ExperimentGroupRate` - 实验组胜率

**方法**:
- `DeltaRate() float64` - 计算胜率差值(实验组 - 对照组)

### 执行流程

```
main.go
    ↓
ExperimentRunner (遍历 8 种先手策略)
    ↓
StrategyComparator (针对每种先手策略)
    ↓                           ↓
对照组策略                    实验组策略
    ↓                           ↓
BulkRunner (100,000轮)      BulkRunner (100,000轮)
    ↓                           ↓
多个 PenneyRound            多个 PenneyRound
    ↓                           ↓
统计胜率                      统计胜率
    ↓                           ↓
        WinRateComparison
                ↓
        格式化表格输出
```

---

# Report

以下是一份 100,000 轮模拟的实验报告样例:

| Index | First Mover | Control Group | Control Group Win Rate | Experiment Group | Experiment Group Win Rate | Delta Rate |
| ----- | ----------- | ------------- | ---------------------- | ---------------- | ------------------------- | ---------- |
| 1     | HHH         | THH           | 0.8752                 | HHH              | 0.0000                    | -0.8752    |
| 2     | HHT         | THH           | 0.7500                 | HHH              | 0.5031                    | -0.2468    |
| 3     | HTH         | HHT           | 0.6680                 | THT              | 0.5013                    | -0.1667    |
| 4     | THH         | TTH           | 0.6691                 | HTH              | 0.4995                    | -0.1696    |
| 5     | HTT         | HHT           | 0.6683                 | THT              | 0.4991                    | -0.1692    |
| 6     | THT         | TTH           | 0.6688                 | HTH              | 0.5011                    | -0.1676    |
| 7     | TTH         | HTT           | 0.7479                 | TTT              | 0.5010                    | -0.2469    |
| 8     | TTT         | HTT           | 0.8767                 | TTT              | 0.0000                    | -0.8767    |

可以通过运行 `go run internal/main.go` 动态复现report.

---

# Conclusion

## 实验观察

通过大量模拟实验, 可以观察得出以下规律:

**对照组 (遵循策略2):**

| 先手序列类型 | 对照组后手 | 胜率区间 |
| --- | --- | --- |
| 极端序列 (HHH, TTT) | THH, HTT | ~0.875 |
| 对称序列 (HHT, TTH) | THH, HTT | ~0.750 |
| 交替序列 (HTH, THT, HTT, THH) | HHT/TTH | ~0.668 |

**实验组 (不遵循策略2):**
- 极端序列: 胜率为 0 (先手后手序列完全相同, 先手必胜)
- 其余情况: 胜率回退至 ~0.50, 即近似随机对决

## 结论

**策略2 的确发挥了作用.** 在所有 8 种先手策略下, 遵循策略2的后手方胜率均显著高于不遵循策略2的后手方.

- **最佳情况**: 先手为极端序列 (HHH/TTT) 时, 策略2贡献了约 0.875 的胜率提升
- **一般情况**: 先手为对称序列 (HHT/TTH) 时, 策略2贡献了约 0.25 的胜率提升
- **最差情况**: 先手为交替序列时, 策略2仍贡献了约 0.17 的胜率提升
