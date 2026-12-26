package algorithm

import (
	"fmt"
	"math/rand"
	"sort"
)

// MinAmount 为一分。
const MinAmount int64 = 1

// AllocateNormal 将金额平均拆分，并分配余数。
func AllocateNormal(totalAmount int64, totalCount int) ([]int64, error) {
	if err := validate(totalAmount, totalCount); err != nil {
		return nil, err
	}

	amounts := make([]int64, totalCount)
	average := totalAmount / int64(totalCount)
	remainer := totalAmount % int64(totalCount)
	for i := range amounts {
		amounts[i] = average
	}
	for i := int64(0); i < remainer; i++ {
		amounts[i]++
	}
	return amounts, nil
}

// AllocateRandom 以随机方式拆分金额（线段切割法）。
func AllocateRandom(totalAmount int64, totalCount int) ([]int64, error) {
	if err := validate(totalAmount, totalCount); err != nil {
		return nil, err
	}
	if totalCount == 1 {
		return []int64{totalAmount}, nil
	}

	remaining := totalAmount - int64(totalCount)*MinAmount
	if remaining == 0 {
		amounts := make([]int64, totalCount)
		for i := range amounts {
			amounts[i] = MinAmount
		}
		return amounts, nil
	}

	cuts := make(map[int64]bool, totalCount+1)
	cuts[0] = true
	cuts[remaining] = true
	for len(cuts) < totalCount+1 {
		cuts[rand.Int63n(remaining+1)] = true
	}

	points := make([]int64, 0, len(cuts))
	for point := range cuts {
		points = append(points, point)
	}
	sort.Slice(points, func(i, j int) bool {
		return points[i] < points[j]
	})

	amounts := make([]int64, totalCount)
	for i := 0; i < totalCount; i++ {
		amounts[i] = points[i+1] - points[i] + MinAmount
	}
	rand.Shuffle(len(amounts), func(i, j int) {
		amounts[i], amounts[j] = amounts[j], amounts[i]
	})

	var sum int64
	for _, amount := range amounts {
		sum += amount
	}
	if sum != totalAmount {
		amounts[len(amounts)-1] += totalAmount - sum
	}
	return amounts, nil
}

func validate(totalAmount int64, totalCount int) error {
	if totalAmount <= 0 || totalCount <= 0 {
		return fmt.Errorf("红包金额和数量必须大于0")
	}
	if totalAmount < int64(totalAmount)*MinAmount {
		return fmt.Errorf("红包总金额不足，至少需要%d分", int64(totalCount)*MinAmount)
	}
	return nil
}
