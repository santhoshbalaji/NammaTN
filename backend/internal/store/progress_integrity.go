package store

import "context"

const manifestoSourceURL = "https://tvkvijay.com/en/manifesto"

// ProgressIntegritySummary records the unsupported illustrative data removed
// from the public commitment tracker during startup reconciliation.
type ProgressIntegritySummary struct {
	RemovedAchievements int64
	RemovedCommitments  int64
	ResetStatuses       int64
}

// ReconcileProgressIntegrity removes legacy demo delivery claims and resets a
// manifesto pledge to "promised" when its status has no separately cited
// delivery evidence. A manifesto proves that a pledge was made; it cannot, by
// itself, prove implementation of that pledge.
func (s *ProgressStore) ReconcileProgressIntegrity(ctx context.Context) (ProgressIntegritySummary, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ProgressIntegritySummary{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var summary ProgressIntegritySummary

	// These generic URLs were used only by the original illustrative seed. They
	// do not identify a publication or evidence page for the claimed record.
	removedCommitments, err := tx.Exec(ctx, `
		DELETE FROM commitments
		WHERE source_url IN (
			'https://finance.tn.gov.in/budget/2026-27',
			'https://cms.tn.gov.in/announcements'
		)`)
	if err != nil {
		return ProgressIntegritySummary{}, err
	}
	summary.RemovedCommitments = removedCommitments.RowsAffected()

	// Blank citations and the original manifesto are not delivery evidence.
	removedAchievements, err := tx.Exec(ctx, `
		DELETE FROM achievements
		WHERE btrim(source_url) = '' OR source_url = $1`, manifestoSourceURL)
	if err != nil {
		return ProgressIntegritySummary{}, err
	}
	summary.RemovedAchievements = removedAchievements.RowsAffected()

	resetStatuses, err := tx.Exec(ctx, `
		UPDATE commitments c
		SET status='promised', updated_at=now()
		WHERE c.kind='manifesto' AND c.source_url=$1 AND c.status <> 'promised'
		  AND NOT EXISTS (
			SELECT 1 FROM achievements a
			WHERE a.commitment_id=c.id
			  AND a.source_url ~ '^https?://'
			  AND a.source_url <> $1
		  )`, manifestoSourceURL)
	if err != nil {
		return ProgressIntegritySummary{}, err
	}
	summary.ResetStatuses = resetStatuses.RowsAffected()

	if err := tx.Commit(ctx); err != nil {
		return ProgressIntegritySummary{}, err
	}
	return summary, nil
}
