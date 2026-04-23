#!/bin/bash

# Check for required argument
if [[ -z "$1" ]] || [[ ! "$1" =~ ^(v0|v1|v2|v3)$ ]]; then
    echo "Usage: $0 <v0|v1|v2|v3>"
    exit 1
fi

VERSION=$1

# Configuration
COMMAND="cicd run --file ../.pipelines/experiments/${VERSION}.yaml"
NUM_RUNS=30

echo "Benchmarking $VERSION: $COMMAND"
echo "Running $NUM_RUNS times..."
echo ""

times=()
successful=0
failed=0

for i in $(seq 1 $NUM_RUNS); do
    start=$(date +%s.%N)
    
    if eval "$COMMAND" > /dev/null 2>&1; then
        ((successful++))
        status="✓"
    else
        ((failed++))
        status="✗"
    fi
    
    end=$(date +%s.%N)
    
    # Clean up containers
    docker container prune -f > /dev/null 2>&1
    elapsed=$(echo "$end - $start" | bc)
    times+=($elapsed)
    
    printf "Run %2d: %8.2f s  %s\n" $i $elapsed "$status"
done

# Calculate statistics
if [ ${#times[@]} -gt 0 ]; then
    sum=0
    min=${times[0]}
    max=${times[0]}
    
    for t in "${times[@]}"; do
        sum=$(echo "$sum + $t" | bc)
        if (( $(echo "$t < $min" | bc -l) )); then min=$t; fi
        if (( $(echo "$t > $max" | bc -l) )); then max=$t; fi
    done
    
    avg=$(echo "scale=3; $sum / ${#times[@]}" | bc)
    
    # Calculate median
    sorted=($(printf '%s\n' "${times[@]}" | sort -n))
    mid=$((${#sorted[@]} / 2))
    if (( ${#sorted[@]} % 2 == 0 )); then
        median=$(echo "scale=3; (${sorted[$mid-1]} + ${sorted[$mid]}) / 2" | bc)
    else
        median=${sorted[$mid]}
    fi
    
    echo ""
    echo "========================================"
    echo "RESULTS ($VERSION)"
    echo "========================================"
    echo "Total runs:        $NUM_RUNS"
    echo "Successful:        $successful"
    echo "Failed:            $failed"
    echo ""
    echo "Run Times (seconds):"
    printf "  Average:         %.3f\n" $avg
    printf "  Min:             %.3f\n" $min
    printf "  Max:             %.3f\n" $max
    printf "  Median:          %.3f\n" $median
    printf "  Total:           %.3f\n" $sum
fi
