# Random Smooth Weighted Round Robin (RSWRR)

随机平滑加权轮询

在 Nginx 提出的 Smooth Weighted Round Robin (SWRR) 算法里，会面临初始时的羊群效应，指对于集群部署的场景下，集群内的多个单机和单机内的多个 WORKER 会做出相同的调度选择

所以我想在当前 SWRR 能打乱连续相同的调度的基础上，引入一定的随机性，从而破坏 SWRR 算法本身因无法感知其他人的调度决策的问题

并且如果需要以 O(1) 的时间查找调度结果，只需要替换 VNSWRR 算法中的调度顺序表计算部分

## Nginx - SWRR

```c [nginx/src/http/ngx_http_upstream_round_robin.c : ngx_http_upstream_get_peer]
for (peer = rrp->peers->peer, i = 0; peer; peer = peer->next, i++) {
    if (peer->down) { continue; }

    if (peer->max_fails && peer->fails >= peer->max_fails && now - peer->checked <= peer->fail_timeout) { continue; }

    if (peer->max_conns && peer->conns >= peer->max_conns) { continue; }

    peer->current_weight += peer->effective_weight;
    total += peer->effective_weight;

    if (peer->effective_weight < peer->weight) {
        peer->effective_weight++;
    }

    if (best == NULL || peer->current_weight > best->current_weight) {
        best = peer;
        p = i;
    }
}
best->current_weight -= total;
return best;
```

这个是 Nginx 实现 SWRR 调度的源码部分。它每一轮去更新 RS 的当前权重，并判断出当前权重最大的节点，在最后 best 减去总权重

注意到 {9-13} 部分的处理比较特殊。一个是它会每一次大循环遍历都累加出总权重，另一个是它的定义权重是会变化的

```c
total += peer->effective_weight;

if (peer->effective_weight < peer->weight) {
    peer->effective_weight++;
}
```

* `peer->weight`: 用户配置定义的权重
* `peer->effective_weight`: 动态的有效权重，初始化为 weight。当和 RS 通信发生错误时减小，后续逐步恢复

这里 `peer->weight` 是，`effective_weight` 其实也是，但是是一个动态变化的有效权重值，初始化为 `weight`。在 Nginx 的设计里，当发生通信错误时就会减小，来降低继续向这个节点转发的可能，然后逐步的恢复

> 参考 `ngx_http_upstream_init_round_robin` 初始化中的赋值，都会有 `peer.weight = peer.effective_weight = server.weight`

## 「扩展思考」 - RSWRR

在系统初始时，通过将所有 `effective_weight` 初始化为 1 来解决 SWRR 的羊群效应并放大随机效果

关于随机因子的引入，提供两种思路。他们在随机性问题上是等价的，区别在于实现随机的开销分配：
1. 选 best 时可以添加随机数判断 `peer->current_weight == best->current_weight` 时是否要替换 `best = peer`，此时随机开销是在每一次调度时计算下一个随机数并判断
2. 打乱可选的 RS 顺序，使在面对相同的当前权重 RS 时的选择因 RS 顺序随机而随机，此时随机开销是在调度器准备阶段整理 RS 存储，可以用 Fisher-Yates 等方式 O(N) 的打乱顺序

## RandomThresholdRSWRR - Start from 1 & Random Choice

这里以随机数的阈值判断来引入随机因子

```c [weight start from 1 & random choice] {all|1-2|3,14|all}
peer.weight = server.weight;
peer.effective_weight = 1;
random(lb_sync_ip:tid)   // different in LBs and WORKERs
for all RS {
    peer->current_weight += peer->effective_weight;
    total += peer->effective_weight;

    if (peer.effective_weight < peer.weight) {
      peer.effective_weight++;
    }

    if (best == NULL
        || peer->current_weight > best->current_weight
        || (peer->current_weight == best->current_weight && random.next() > THRESHOLD))
    {
        best = peer;
    }
}
best->current_weight -= total;
return best;
```

{1-2} 我们将 `effective_weight` 初始化为 1，`weight` 初始化为定义值

{3, 14} 然后引入随机数来判断，当比较的两个 RS 当前权重相等时，只有随机结果超过阈值才会更新 best，从而打乱调度顺序

其他部分仿照 Nginx，逐步更新 `effective_weight` 和更新 best 的当前权重值

最终的调度顺序表会分为两部分：
* 总权重增长 Step
* 总权重稳定 Step

我们以三台服务器为例，他们的配置权重分别为 2, 3, 4

这里 [`current_weight`] 表示它因当前权重最大被选中 或 有多个最大，但在随机选择中被选中；(`total_weight`) 表示当前轮次累加得到的总权重值。选择时我们先不考虑随机因素

| Server | eff | cur | eff | cur | cur | eff | cur | cur | eff | cur | cur |
|--------|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|-----|
| A(2)   | 1   | [1] | 2   | -2  | 0   | 2   | 0   | 2   | 2   | 2   | [4] |
| B(3)   | 1   | 1   | 2   | 1   | [3] | 3   | -3  | 0   | 3   | 0   | 3   |
| C(4)   | 1   | 1   | 2   | 1   | 3   | 3   | 3   | [6] | 4   | -2  | 2   |
| total  |     | (3) |     |     | (6) |     |     | (8) |     |     | (9) |

在总权重增长到用户配置定义的总权重过程中，调度选择为 A-B-C

可以看到，在权重增长的过程中，可以很有效的打乱和均分初期的调度结果。因所有 RS 的初始权重相同，使得在运行初期可以在所有 RS 中进行随机

| Server |     |    |     |    |      |    |     |    |     |    |     |    |     |    |     |    |     |    |     |
|--------|-----|----|-----|----|------|----|-----|----|-----|----|-----|----|-----|----|-----|----|-----|----|-----|
| A(2)   | [4] | -5 | -3  | -3 | -1   | -1 | 1   | 1  | 3   | 3  | [5] | -4 | -2  | -2 | 0   | 0  | 2   | 2  | [4] |
| B(3)   | 3   | 3  | [6] | -3 | 0    | 0  | 3   | 3  | [6] | -3 | 0   | 0  | 3   | 3  | [6] | -3 | 0   | 0  | 3   |
| C(4)   | 2   | 2  | 6   | 6  | [10] | 1  | [5] | -4 | 0   | 0  | 4   | 4  | [8] | -1 | 3   | 3  | [7] | -2 | 2   |

当权重增长到配置权重后，就可以像正常的SWRR一样的运行了。调度选择为 A-B-C-C-B-A-C-B-C

最终完整的调度顺序也是比较理想的

这个SWRR方案的好处是实现逻辑简单、解决了集群内统一调度的问题，但是这没有实现VNSWRR的预计算的O(1)调度

## RandomSequenceRSWRR - Shuffle Peers

另一种实现随机性的方式是通过在每次调度前打乱服务器节点的顺序。这种方式在调度前打乱节点顺序，使得在权重相等时的选择变得随机。

这种方式的优势在于随机性计算只在调度前进行一次，而不是在每次比较时进行，可以减少随机数生成的开销。

> 当我们考虑到 VNSWRR 的预计算方式实现 O(1) 时间的调度时，参考 VNSWRR 里引入随机因子的方式，打乱顺序的方案更加合理，因为它在运行到稳定状态以后可以进入相同的调度顺序循环，避免一直尝试以随机数判断阈值导致需要重新计算调度顺序表

> 考虑到 VNSWRR 预计算开销的问题，可能会引入分步计算的方式。为了减少第一步的总步长，可以改为将 `effective_weight` 初始化为最低权重。这样第一步的步长就从 `max_weight - 1` 缩小到 `max_weight - min_weight`，而由于起始时相同的 `effective_weight`，同样可以达到引入随机的目的