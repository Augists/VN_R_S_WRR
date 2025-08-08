#!/bin/bash

# 运行所有算法（默认）
# go run examples/main.go -config conf/config.json

# 仅运行SWRR算法
# go run examples/main.go -config conf/config.json -algorithms swrr

# 仅运行基于随机阈值的RSWRR算法
# go run examples/main.go -config conf/config.json -algorithms rswrr-threshold

# 仅运行基于随机顺序的RSWRR算法
# go run examples/main.go -config conf/config.json -algorithms rswrr-shuffle

# 运行所有RSWRR算法
# go run examples/main.go -config conf/config.json -algorithms rswrr-all

# 仅运行基于SWRR的VNSWRR算法
# go run examples/main.go -config conf/config.json -algorithms vnswrr-swrr

# 仅运行基于RSWRR的VNSWRR算法
# go run examples/main.go -config conf/config.json -algorithms vnswrr-rswrr

# 运行所有基于SWRR的算法
# go run examples/main.go -config conf/config.json -algorithms swrr-like

# 运行所有基于RSWRR的算法
go run examples/main.go -config conf/config.json -algorithms rswrr-like

# 使用不同的配置文件运行
# go run examples/main.go -config conf/equal_weights.json -algorithms swrr-like
# go run examples/main.go -config conf/many_servers.json -algorithms swrr-like
# go run examples/main.go -config conf/high_weight_diff.json -algorithms swrr-like