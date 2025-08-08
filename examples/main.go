package main

import (
	"flag"
	"fmt"
	"strings"

	"wrr/peer"
	"wrr/rswrr"
	"wrr/swrr"
	"wrr/vnswrr"
)

// calculateWeight 计算所有服务器节点的权重和最大权重和最小权重
func calculateWeight(peers []*peer.Peer) (int, int, int) {
	total := 0
	max := 0
	min := 0
	for _, peer := range peers {
		total += peer.Weight
		if peer.Weight > max {
			max = peer.Weight
		}
		if peer.Weight < min || min == 0 {
			min = peer.Weight
		}
	}
	return total, max, min
}

// contains 检查字符串切片是否包含指定的字符串
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// clonePeers 创建Peer数组的深拷贝
func clonePeers(peers []*peer.Peer) []*peer.Peer {
	clone := make([]*peer.Peer, len(peers))
	for i, p := range peers {
		clone[i] = &peer.Peer{
			Name:            p.Name,
			Weight:          p.Weight,
			EffectiveWeight: p.EffectiveWeight,
			CurrentWeight:   p.CurrentWeight,
			Down:            p.Down,
			MaxFails:        p.MaxFails,
			Fails:           p.Fails,
			MaxConns:        p.MaxConns,
			Conns:           p.Conns,
			FailTimeout:     p.FailTimeout,
			Checked:         p.Checked,
		}
	}
	return clone
}

func main() {
	// 定义命令行参数
	configFile := flag.String("config", "conf/config.json", "Path to the configuration file")
	algorithms := flag.String("algorithms", "all", "Comma-separated list of algorithms to run:\n"+
		"all - run all algorithms\n"+
		"swrr - Nginx standard SWRR algorithm\n"+
		"rswrr-threshold - RSWRR with random threshold\n"+
		"rswrr-shuffle - RSWRR with peer shuffling\n"+
		"rswrr-all - both RSWRR algorithms\n"+
		"vnswrr-swrr - VNSWRR based on SWRR\n"+
		"vnswrr-rswrr - VNRSWRR based on RSWRR (shuffle version)\n"+
		"vnswrr-all - both VNSWRR algorithms\n"+
		"swrr-like - all SWRR-based algorithms (swrr + vnswrr-swrr)\n"+
		"rswrr-like - all RSWRR-based algorithms (rswrr-threshold + rswrr-shuffle + vnswrr-rswrr)")
	flag.Parse()

	// 解析算法参数
	algoList := strings.Split(*algorithms, ",")
	runAll := contains(algoList, "all")

	// 基础算法
	runSWRR := runAll || contains(algoList, "swrr") || contains(algoList, "swrr-like")
	runRSWRRThreshold := runAll || contains(algoList, "rswrr-threshold") || contains(algoList, "rswrr-all") || contains(algoList, "rswrr-like")
	runRSWRRShuffle := runAll || contains(algoList, "rswrr-shuffle") || contains(algoList, "rswrr-all") || contains(algoList, "rswrr-like")

	// VNSWRR算法
	runVNSWRRSWRR := runAll || contains(algoList, "vnswrr-swrr") || contains(algoList, "vnswrr-all") || contains(algoList, "swrr-like")
	runVNRSWRR := runAll || contains(algoList, "vnswrr-rswrr") || contains(algoList, "vnswrr-all") || contains(algoList, "rswrr-like")

	// 从配置文件加载服务器节点
	peers, err := peer.LoadPeersFromConfig(*configFile)
	if err != nil {
		fmt.Printf("Failed to load peers from config: %v\n", err)
		return
	}

	// 计算总权重、最大权重和最小权重
	totalWeight, maxWeight, minWeight := calculateWeight(peers)

	// 根据算法类型计算测试轮次
	swrrTestRounds := totalWeight                                       // SWRR算法测试轮次
	rswrrThresholdTestRounds := (maxWeight - minWeight) + 2*totalWeight // RSWRR阈值算法测试轮次
	rswrrShuffleTestRounds := (maxWeight - minWeight) + totalWeight     // RSWRR乱序算法测试轮次
	vnswrrTestRounds := totalWeight                                     // VNSWRR算法测试轮次
	// VNRSWRR使用与RSWRR乱序算法相同的测试轮次
	vnswrrRswrrTestRounds := (maxWeight - minWeight) + totalWeight // VNRSWRR算法测试轮次

	fmt.Printf("测试环境：从%s加载服务器节点\n", *configFile)
	fmt.Printf("总权重为%d，最大权重为%d，最小权重为%d\n", totalWeight, maxWeight, minWeight)
	fmt.Printf("运行算法: %s\n", *algorithms)
	fmt.Println()

	// 初始化算法实例（为每个算法创建独立的Peer副本）
	var swrrAlg *swrr.SWRR
	var rswrrThresholdAlg *rswrr.RSWRR
	var rswrrShuffleAlg *rswrr.RSWRR
	var vnswrrSWRRAlg *vnswrr.VNSWRR
	var vnswrrRSWRRAlg *vnswrr.VNRSWRR

	// 测试SWRR算法
	if runSWRR {
		fmt.Println("1. SWRR算法 (Nginx标准实现):")
		swrrPeers := clonePeers(peers)
		swrrAlg = swrr.New(swrrPeers)
		swrrResult := swrrAlg.RunSchedule(swrrTestRounds)
		fmt.Printf("调度序列: %s\n", strings.Join(swrrResult, " -> "))
		fmt.Println()
	}

	// 测试基于随机阈值的RSWRR算法
	if runRSWRRThreshold {
		fmt.Println("2. RSWRR算法 (基于随机阈值):")
		rswrrThresholdPeers := clonePeers(peers)
		rswrrThresholdAlg = rswrr.New(rswrrThresholdPeers, rswrr.RandomThresholdAlgorithm)
		rswrrThresholdResult := rswrrThresholdAlg.RunSchedule(rswrrThresholdTestRounds, rswrr.RandomThresholdAlgorithm)
		// 在初始化阶段和稳定阶段之间添加分隔符
		if len(rswrrThresholdResult) > maxWeight-minWeight {
			phase1 := rswrrThresholdResult[:maxWeight-minWeight]
			phase2 := rswrrThresholdResult[maxWeight-minWeight:]
			fmt.Printf("调度序列: %s | %s\n", strings.Join(phase1, " -> "), strings.Join(phase2, " -> "))
		} else {
			fmt.Printf("调度序列: %s\n", strings.Join(rswrrThresholdResult, " -> "))
		}
		fmt.Println()
	}

	// 测试基于随机顺序的RSWRR算法
	if runRSWRRShuffle {
		fmt.Println("3. RSWRR算法 (基于随机顺序):")
		rswrrShufflePeers := clonePeers(peers)
		rswrrShuffleAlg = rswrr.New(rswrrShufflePeers, rswrr.RandomSequenceAlgorithm)
		rswrrShuffleResult := rswrrShuffleAlg.RunSchedule(rswrrShuffleTestRounds, rswrr.RandomSequenceAlgorithm)
		// 在初始化阶段和稳定阶段之间添加分隔符
		if len(rswrrShuffleResult) > maxWeight-minWeight {
			phase1 := rswrrShuffleResult[:maxWeight-minWeight]
			phase2 := rswrrShuffleResult[maxWeight-minWeight:]
			fmt.Printf("调度序列: %s | %s\n", strings.Join(phase1, " -> "), strings.Join(phase2, " -> "))
		} else {
			fmt.Printf("调度序列: %s\n", strings.Join(rswrrShuffleResult, " -> "))
		}
		fmt.Println()
	}

	// 测试基于SWRR的VNSWRR算法
	if runVNSWRRSWRR {
		fmt.Println("4. VNSWRR算法 (基于SWRR):")
		vnswrrSWRRPeers := clonePeers(peers)
		vnswrrSWRRAlg = vnswrr.New(vnswrrSWRRPeers)
		vnswrrSWRRResult := vnswrrSWRRAlg.RunSchedule(vnswrrTestRounds)
		fmt.Printf("调度序列: %s\n", strings.Join(vnswrrSWRRResult, " -> "))
		fmt.Println()
	}

	// 测试基于RSWRR的VNSWRR算法 (VNRSWRR)
	if runVNRSWRR {
		fmt.Println("5. VNRSWRR算法 (基于乱序RSWRR):")
		vnswrrRSWRRPeers := clonePeers(peers)
		vnswrrRSWRRAlg = vnswrr.NewVNRSWRR(vnswrrRSWRRPeers)
		vnswrrRSWRRResult := vnswrrRSWRRAlg.RunSchedule(vnswrrRswrrTestRounds)
		// 在初始化阶段和稳定阶段之间添加分隔符
		if len(vnswrrRSWRRResult) > maxWeight-minWeight {
			phase1 := vnswrrRSWRRResult[:maxWeight-minWeight]
			phase2 := vnswrrRSWRRResult[maxWeight-minWeight:]
			fmt.Printf("调度序列: %s | %s\n", strings.Join(phase1, " -> "), strings.Join(phase2, " -> "))
		} else {
			fmt.Printf("调度序列: %s\n", strings.Join(vnswrrRSWRRResult, " -> "))
		}
		fmt.Println()
	}
}
