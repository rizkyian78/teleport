package api

import (
	"smartload/internal/model"
	"smartload/internal/service"

	"github.com/gofiber/fiber/v2"
)

func OptimizeHandler(c *fiber.Ctx) error {
	var req model.OptimizeRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"error": "invalid request body"})
	}

	if len(req.Orders) == 0 {
		return c.JSON(fiber.Map{
			"truck_id": req.Truck.ID,
			"message":  "no orders provided",
		})
	}

	solutions := service.OptimizePareto(req.Truck, req.Orders)

	var best service.Solution
	for _, s := range solutions {
		if s.Payout > best.Payout {
			best = s
		}
	}

	mapSolution := func(s service.Solution) model.ParetoSolutionResponse {
		var ids []string
		for i, o := range req.Orders {
			if s.Mask&(1<<i) != 0 {
				ids = append(ids, o.ID)
			}
		}
		return model.ParetoSolutionResponse{
			SelectedOrderIDs: ids,
			TotalPayoutCents: s.Payout,
			TotalWeightLbs:   s.Weight,
			TotalVolumeCuft:  s.Volume,
			UtilizationScore: s.Utilization,
		}
	}

	var frontier []model.ParetoSolutionResponse
	for _, s := range solutions {
		frontier = append(frontier, mapSolution(s))
	}

	return c.JSON(model.OptimizeResponse{
		TruckID:        req.Truck.ID,
		BestRevenue:    mapSolution(best),
		ParetoFrontier: frontier,
	})
}
