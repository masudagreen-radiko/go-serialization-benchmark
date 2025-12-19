#!/bin/bash
echo "| Serializer | ns/op | Serialized Size (B) | Allocs (B/op) | Allocs Count |"
echo "|------------|-------|---------------------|---------------|--------------|"
grep "^Benchmark" benchmark_results.txt | \
awk '{
    name = $1
    gsub(/BenchmarkSerializers\//, "", name)
    gsub(/-[0-9]+$/, "", name)
    
    for(i=2; i<=NF; i++) {
        if ($i ~ /^[0-9.]+$/ && $(i+1) == "ns/op") {
            ns_op = $i
        }
        if ($i ~ /^[0-9.]+$/ && $(i+1) == "B/size") {
            b_size = $i
        }
        if ($i ~ /^[0-9]+$/ && $(i+1) == "B/op") {
            b_op = $i
        }
        if ($i ~ /^[0-9]+$/ && $(i+1) == "allocs/op") {
            allocs_op = $i
        }
    }
    printf "| %s | %.2f | %.2f | %s | %s |\n", name, ns_op, b_size, b_op, allocs_op
}'
