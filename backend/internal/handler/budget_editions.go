package handler

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"nammatn/backend/internal/budgetdata"
	"nammatn/backend/internal/budgetyear"
	"nammatn/backend/internal/store"
)

// The embedded budget books (demand, works, Publication No. 60) come one
// edition per fiscal year (budgetdata/editions.go). A public read only ever
// sees an edition whose year is published: a year cloned forward as a draft,
// or a book deployed before Finance publishes its year, stays hidden.

// publicEditions keeps the editions whose year is published. With no budget
// store (tests) every edition is public. When no year is published at all
// (an empty database), every edition except the draft years is kept so a
// fresh install still shows its books.
func publicEditions(ctx context.Context, budget *store.BudgetStore, editions []string) ([]string, error) {
	if budget == nil {
		return editions, nil
	}
	published, err := budget.ListYears(ctx, false)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, y := range editions {
		if slices.Contains(published, y) {
			out = append(out, y)
		}
	}
	if len(published) > 0 {
		return out, nil
	}
	all, err := budget.ListYears(ctx, true)
	if err != nil {
		return nil, err
	}
	for _, y := range editions {
		if !slices.Contains(all, y) {
			out = append(out, y)
		}
	}
	return out, nil
}

// editionForRequest resolves which edition a public read shows. ?year= must
// name a published year that has an edition (ok is false otherwise: 404);
// without it, the edition of the current budget year, else the closest
// earlier one (a new year's book may not be out yet).
func editionForRequest(r *http.Request, budget *store.BudgetStore, editions []string) (string, bool, error) {
	public, err := publicEditions(r.Context(), budget, editions)
	if err != nil {
		return "", false, err
	}
	if fy := strings.TrimSpace(r.URL.Query().Get("year")); fy != "" {
		if !budgetyear.Valid(fy) || !slices.Contains(public, fy) {
			return "", false, nil
		}
		return fy, true, nil
	}
	fy := budgetdata.ClosestEdition(public, requestedOrCurrentYear(r, budget))
	return fy, fy != "", nil
}

// closestPublicEdition is the public edition nearest to fy ("" when none).
func closestPublicEdition(ctx context.Context, budget *store.BudgetStore, editions []string, fy string) (string, error) {
	public, err := publicEditions(ctx, budget, editions)
	if err != nil {
		return "", err
	}
	return budgetdata.ClosestEdition(public, fy), nil
}
