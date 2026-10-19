package dtos

import domain "recova/internal/domain/settlementops"

type ReconcileRequest struct {
	Provider string                     `json:"provider" binding:"required"`
	Rows     []domain.ReconciliationRow `json:"rows" binding:"required,min=1"`
}

type SetPolicyRequest struct {
	domain.PayoutPolicy
}

type SaveRouteRequest struct {
	domain.RouteCandidate
}
