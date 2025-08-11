package main

import (
	"flag"
	"fmt"
	"slices"
	"strings"

	"wrr/peer"
	"wrr/rswrr"
	"wrr/swrr"
	"wrr/vnswrr"
)

// calculateWeight calculates the total weight, maximum weight and minimum weight of all server nodes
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

// contains checks if a string slice contains a specified string
func contains(slice []string, item string) bool {
	return slices.Contains(slice, item)
}

// clonePeers creates a deep copy of the Peer array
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
	// Define command line arguments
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

	// Parse algorithm arguments
	algoList := strings.Split(*algorithms, ",")
	runAll := contains(algoList, "all")

	// Base algorithms
	runSWRR := runAll || contains(algoList, "swrr") || contains(algoList, "swrr-like")
	runRSWRRThreshold := runAll || contains(algoList, "rswrr-threshold") || contains(algoList, "rswrr-all") || contains(algoList, "rswrr-like")
	runRSWRRShuffle := runAll || contains(algoList, "rswrr-shuffle") || contains(algoList, "rswrr-all") || contains(algoList, "rswrr-like")

	// VNSWRR algorithms
	runVNSWRRSWRR := runAll || contains(algoList, "vnswrr-swrr") || contains(algoList, "vnswrr-all") || contains(algoList, "swrr-like")
	runVNRSWRR := runAll || contains(algoList, "vnswrr-rswrr") || contains(algoList, "vnswrr-all") || contains(algoList, "rswrr-like")

	// Load server nodes from configuration file
	peers, err := peer.LoadPeersFromConfig(*configFile)
	if err != nil {
		fmt.Printf("Failed to load peers from config: %v\n", err)
		return
	}

	// Calculate total weight, maximum weight and minimum weight
	totalWeight, maxWeight, minWeight := calculateWeight(peers)

	// Calculate test rounds based on algorithm type
	swrrTestRounds := totalWeight                                       // SWRR algorithm test rounds
	rswrrThresholdTestRounds := (maxWeight - minWeight) + 2*totalWeight // RSWRR threshold algorithm test rounds
	rswrrShuffleTestRounds := (maxWeight - minWeight) + totalWeight     // RSWRR shuffle algorithm test rounds
	vnswrrTestRounds := totalWeight                                     // VNSWRR algorithm test rounds
	// VNRSWRR uses the same test rounds as RSWRR shuffle algorithm
	vnswrrRswrrTestRounds := (maxWeight - minWeight) + totalWeight // VNRSWRR algorithm test rounds

	fmt.Printf("Testing environment: Load server nodes from %s\n", *configFile)
	fmt.Printf("Total weight: %d, Max weight: %d, Min weight: %d\n", totalWeight, maxWeight, minWeight)
	fmt.Printf("Running algorithms: %s\n", *algorithms)
	fmt.Println()

	// Initialize algorithm instances (create independent Peer copies for each algorithm)
	var swrrAlg *swrr.SWRR
	var rswrrThresholdAlg *rswrr.RSWRR
	var rswrrShuffleAlg *rswrr.RSWRR
	var vnswrrSWRRAlg *vnswrr.VNSWRR
	var vnswrrRSWRRAlg *vnswrr.VNRSWRR

	// Test SWRR algorithm
	if runSWRR {
		fmt.Println("1. SWRR Algorithm (Nginx standard implementation):")
		swrrPeers := clonePeers(peers)
		swrrAlg = swrr.New(swrrPeers)
		swrrResult := swrrAlg.RunSchedule(swrrTestRounds)
		fmt.Printf("Scheduling sequence: %s\n", strings.Join(swrrResult, " -> "))
		fmt.Println()
	}

	// Test RSWRR algorithm based on random threshold
	if runRSWRRThreshold {
		fmt.Println("2. RSWRR Algorithm (based on random threshold):")
		rswrrThresholdPeers := clonePeers(peers)
		rswrrThresholdAlg = rswrr.New(rswrrThresholdPeers, rswrr.RandomThresholdAlgorithm)
		rswrrThresholdResult := rswrrThresholdAlg.RunSchedule(rswrrThresholdTestRounds, rswrr.RandomThresholdAlgorithm)
		// Add separator between initialization phase and stable phase
		if len(rswrrThresholdResult) > maxWeight-minWeight {
			phase1 := rswrrThresholdResult[:maxWeight-minWeight]
			phase2 := rswrrThresholdResult[maxWeight-minWeight:]
			fmt.Printf("Scheduling sequence: %s | %s\n", strings.Join(phase1, " -> "), strings.Join(phase2, " -> "))
		} else {
			fmt.Printf("Scheduling sequence: %s\n", strings.Join(rswrrThresholdResult, " -> "))
		}
		fmt.Println()
	}

	// Test RSWRR algorithm based on random sequence
	if runRSWRRShuffle {
		fmt.Println("3. RSWRR Algorithm (based on random sequence):")
		rswrrShufflePeers := clonePeers(peers)
		rswrrShuffleAlg = rswrr.New(rswrrShufflePeers, rswrr.RandomSequenceAlgorithm)
		rswrrShuffleResult := rswrrShuffleAlg.RunSchedule(rswrrShuffleTestRounds, rswrr.RandomSequenceAlgorithm)
		// Add separator between initialization phase and stable phase
		if len(rswrrShuffleResult) > maxWeight-minWeight {
			phase1 := rswrrShuffleResult[:maxWeight-minWeight]
			phase2 := rswrrShuffleResult[maxWeight-minWeight:]
			fmt.Printf("Scheduling sequence: %s | %s\n", strings.Join(phase1, " -> "), strings.Join(phase2, " -> "))
		} else {
			fmt.Printf("Scheduling sequence: %s\n", strings.Join(rswrrShuffleResult, " -> "))
		}
		fmt.Println()
	}

	// Test VNSWRR algorithm based on SWRR
	if runVNSWRRSWRR {
		fmt.Println("4. VNSWRR Algorithm (based on SWRR):")
		vnswrrSWRRPeers := clonePeers(peers)
		vnswrrSWRRAlg = vnswrr.New(vnswrrSWRRPeers)
		vnswrrSWRRResult := vnswrrSWRRAlg.RunSchedule(vnswrrTestRounds)
		fmt.Printf("Scheduling sequence: %s\n", strings.Join(vnswrrSWRRResult, " -> "))
		fmt.Println()
	}

	// Test VNSWRR algorithm based on RSWRR (VNRSWRR)
	if runVNRSWRR {
		fmt.Println("5. VNRSWRR Algorithm (based on shuffled RSWRR):")
		vnswrrRSWRRPeers := clonePeers(peers)
		vnswrrRSWRRAlg = vnswrr.NewVNRSWRR(vnswrrRSWRRPeers)
		vnswrrRSWRRResult := vnswrrRSWRRAlg.RunSchedule(vnswrrRswrrTestRounds)
		// Add separator between initialization phase and stable phase
		if len(vnswrrRSWRRResult) > maxWeight-minWeight {
			phase1 := vnswrrRSWRRResult[:maxWeight-minWeight]
			phase2 := vnswrrRSWRRResult[maxWeight-minWeight:]
			fmt.Printf("Scheduling sequence: %s | %s\n", strings.Join(phase1, " -> "), strings.Join(phase2, " -> "))
		} else {
			fmt.Printf("Scheduling sequence: %s\n", strings.Join(vnswrrRSWRRResult, " -> "))
		}
		fmt.Println()
	}
}
