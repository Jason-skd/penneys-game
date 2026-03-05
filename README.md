# Introduction

由沃尔特·彭尼提出的彭尼游戏, 向我们展示了数学如何迷惑人们的直觉. 本项目针对彭尼游戏核心奥秘中的第二条: 后手方第一位必须选择先手方第二位取反, 提出质疑.

>[!info] Penney's Game 彭尼游戏
>1. 两名玩家各自选择一个长度为 3 的硬币序列(H=正面, T=反面)
>2. 不断抛掷硬币, 直到某个玩家的序列出现在连续结果中
>3. 先出现序列的玩家获胜

---

# Question

## Core Strategy

彭尼游戏是个巧妙的后手必胜游戏, 只要后手按照一定的策略, 他在这场游戏中的胜率能远远高于先手.

>[!warn] 核心策略
>假定先手方选择了 $A\ B\ C$
>后手方选择的 $D\ E\ F$ 只需遵守以下契约: 
>1. 末二位恰为先手方的首二位( $E = A, F = b$ )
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

## `PenneyRound`

Given: 双方的选择
When: `IsWin() Boolean` 获取这盘游戏后手是否胜利
Then: 玩一盘Penney's Game, 并返回结果

## `BulkRunner`

Given: 双方的选择, 游戏的局数
When: `GetWinRate() float` 获取后手方的胜率
Then: 玩大量的Penney's Game, 并返回结果

## `StrategyComparator`

Given: 先手方的选择, 游戏的局数
When: `CompareResult() WinRateComparison` 获取胜率对比
Then: 根据两种策略提供两套后手方选择, 进行大量的Penney's Game, 并返回结果

>`WinRateComparison` : `ControlGroup float, ExperimentalGroup float` 同时承担轻量分析与格式化

## `ExperimentRunner`

Given: -
When: `Experiment() string`输出实验报告
Then: -

---

# Report

这是一份report样例

```
Index First Mover Control Group Control Group Win Rate Experiment Group Experiment Group Win Rate Delta Rate

1 HHT THH 0.7527 HHH 0.5006 -0.2522

2 HTH HHT 0.6676 THT 0.5009 -0.1667

3 THH TTH 0.6642 HTH 0.4987 -0.1655

4 HTT HHT 0.6678 THT 0.5006 -0.1672

5 THT TTH 0.6637 HTH 0.5002 -0.1635

6 TTH HTT 0.7505 TTT 0.4970 -0.2535
```

可以通过运行 `internal/main.go` 动态复现report.
通过这份report样例, 可以观察得出以下结论: 
1. 遵循策略2, 可以让4种情况的胜率处于0.66左右, 另甚至让2中情况胜率高于0.75
2. 不遵循策略2, 胜率明显回退, 
