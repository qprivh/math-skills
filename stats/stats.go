package stats

import (
	"math"
	"sort"
)

func Average(nums []float64) int {
	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	return int(math.Round(sum / float64(len(nums))))
}

func Median(nums []float64) int {
	sorted := make([]float64, len(nums))
	copy(sorted, nums)
	sort.Float64s(sorted)

	n := len(sorted)
	if n%2 == 0 {
		return int(math.Round((sorted[n/2-1] + sorted[n/2]) / 2))
	}
	return int(math.Round(sorted[n/2]))
}

func Variance(nums []float64) int {
	avg := float64(Average(nums))
	sum := 0.0
	for _, n := range nums {
		diff := n - avg
		sum += diff * diff
	}
	return int(math.Round(sum / float64(len(nums))))
}

func StandardDeviation(nums []float64) int {
	return int(math.Round(math.Sqrt(float64(Variance(nums)))))
}
