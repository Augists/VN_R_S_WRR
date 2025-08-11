#!/bin/bash

# Run all algorithms (default)
go run examples/main.go -config conf/config.json

# Run SWRR algorithm only
# go run examples/main.go -config conf/config.json -algorithms swrr

# Run RSWRR algorithm based on random threshold only
# go run examples/main.go -config conf/config.json -algorithms rswrr-threshold

# Run RSWRR algorithm based on random sequence only
# go run examples/main.go -config conf/config.json -algorithms rswrr-shuffle

# Run all RSWRR algorithms
# go run examples/main.go -config conf/config.json -algorithms rswrr-all

# Run VNSWRR algorithm based on SWRR only
# go run examples/main.go -config conf/config.json -algorithms vnswrr-swrr

# Run VNSWRR algorithm based on RSWRR only
# go run examples/main.go -config conf/config.json -algorithms vnswrr-rswrr

# Run all SWRR-based algorithms
# go run examples/main.go -config conf/config.json -algorithms swrr-like

# Run all RSWRR-based algorithms
# go run examples/main.go -config conf/config.json -algorithms rswrr-like

# Run with different configuration files
# go run examples/main.go -config conf/equal_weights.json -algorithms swrr-like
# go run examples/main.go -config conf/many_servers.json -algorithms swrr-like
# go run examples/main.go -config conf/high_weight_diff.json -algorithms swrr-like