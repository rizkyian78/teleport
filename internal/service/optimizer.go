package service

import (
	"time"

	"smartload/internal/model"
)

const (
	weightBucketSize = 500 // lbs
	volumeBucketSize = 100 // cuft
)

type Solution struct {
	Mask        int
	Payout      int64
	Weight      int64
	Volume      int64
	Utilization int64
}

type memoKey struct {
	mask   int
	wb     int
	vb     int
	hazmat bool
}

func OptimizePareto(truck model.Truck, orders []model.Order) []Solution {
	n := len(orders)
	maxW := truck.MaxWeightLbs
	maxV := truck.MaxVolumeCuft

	var pareto []Solution
	memo := make(map[memoKey]int64, 1<<16)

	addSolution := func(sol Solution) {
		tmp := pareto[:0]
		for _, e := range pareto {
			if dominates(sol, e) {
				continue
			}
			if dominates(e, sol) {
				return
			}
			tmp = append(tmp, e)
		}
		pareto = append(tmp, sol)
	}

	var dfs func(
		mask int,
		weight, volume, payout int64,
		hazmat *bool,
		maxPickup, minDelivery time.Time,
	)

	dfs = func(mask int, weight, volume, payout int64,
		hazmat *bool, maxPickup, minDelivery time.Time) {

		if weight > maxW || volume > maxV {
			return
		}

		hz := false
		if hazmat != nil {
			hz = *hazmat
		}

		key := memoKey{
			mask:   mask,
			wb:     int(weight / weightBucketSize),
			vb:     int(volume / volumeBucketSize),
			hazmat: hz,
		}

		if prev, ok := memo[key]; ok && prev >= payout {
			return
		}
		memo[key] = payout

		util := (weight*10000)/maxW + (volume*10000)/maxV

		addSolution(Solution{
			Mask:        mask,
			Payout:      payout,
			Weight:      weight,
			Volume:      volume,
			Utilization: util,
		})

		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				continue
			}

			o := orders[i]

			if hazmat != nil && *hazmat != o.IsHazmat {
				continue
			}

			pickup, _ := time.Parse("2006-01-02", o.PickupDate)
			delivery, _ := time.Parse("2006-01-02", o.DeliveryDate)

			if !maxPickup.IsZero() && pickup.After(minDelivery) {
				continue
			}

			newMaxPickup := maxPickup
			if pickup.After(maxPickup) {
				newMaxPickup = pickup
			}

			newMinDelivery := minDelivery
			if minDelivery.IsZero() || delivery.Before(minDelivery) {
				newMinDelivery = delivery
			}

			h := o.IsHazmat
			dfs(
				mask|(1<<i),
				weight+o.WeightLbs,
				volume+o.VolumeCuft,
				payout+o.PayoutCents,
				&h,
				newMaxPickup,
				newMinDelivery,
			)
		}
	}

	dfs(0, 0, 0, 0, nil, time.Time{}, time.Time{})
	return pareto
}

func dominates(a, b Solution) bool {
	return a.Payout >= b.Payout &&
		a.Utilization >= b.Utilization &&
		(a.Payout > b.Payout || a.Utilization > b.Utilization)
}
