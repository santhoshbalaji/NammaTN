package tngis

import (
	"context"
	"fmt"
	"strings"

	"nammatn/backend/internal/store"
)

// TNGIS river layer (verified live 2026-07): generic_viewer:river — 15,710
// MultiLineString bank/channel segments. Names are sparse and unreliable
// (discr_l2 occasionally carries "River Palavaru", usually just "River"), so
// this is a display layer, never assets.
const (
	layerRivers   = "generic_viewer:river"
	riverPageSize = 2000
)

// RiverSyncResult reports one river-segment sync run.
type RiverSyncResult struct {
	Segments int `json:"segments"`
	Deleted  int `json:"deleted"`
}

// RiverSyncer ingests the TNGIS river layer into river_segments.
type RiverSyncer struct {
	client   *Client
	segments *store.RiverSegmentStore
}

func NewRiverSyncer(segments *store.RiverSegmentStore) *RiverSyncer {
	return &RiverSyncer{client: NewClient(), segments: segments}
}

// SyncRivers pulls all river segments (sorted pages) and mirrors them exactly:
// segments gone upstream are deleted (no issue links — hard delete is safe).
func (s *RiverSyncer) SyncRivers(ctx context.Context, progress func(msg string)) (RiverSyncResult, error) {
	say := func(format string, args ...any) {
		if progress != nil {
			progress(fmt.Sprintf(format, args...))
		}
	}
	var res RiverSyncResult
	start, err := s.segments.DBNow(ctx)
	if err != nil {
		return res, fmt.Errorf("read db clock: %w", err)
	}

	for offset := 0; ; offset += riverPageSize {
		page, err := s.client.GetFeaturesSorted(ctx, layerRivers, "", "object_id", riverPageSize, offset)
		if err != nil {
			return res, fmt.Errorf("rivers page @%d: %w", offset, err)
		}
		inputs := make([]store.RiverSegmentInput, 0, len(page))
		for _, f := range page {
			if len(f.Geometry) == 0 {
				continue
			}
			inputs = append(inputs, store.RiverSegmentInput{
				SourceRef: fmt.Sprintf("river:%d", f.Int("object_id")),
				Name:      riverSegmentName(f),
				GeomJSON:  string(f.Geometry),
			})
		}
		n, err := s.segments.UpsertSegments(ctx, inputs)
		if err != nil {
			return res, fmt.Errorf("upsert rivers @%d: %w", offset, err)
		}
		res.Segments += n
		say("rivers: +%d (total %d)", n, res.Segments)
		if len(page) < riverPageSize {
			break
		}
	}

	deleted, err := s.segments.DeleteMissing(ctx, start)
	if err != nil {
		return res, fmt.Errorf("delete missing: %w", err)
	}
	res.Deleted = deleted
	say("done: %d segments, %d deleted", res.Segments, res.Deleted)
	return res, nil
}

// riverSegmentName extracts a display name where the source has one. Generic
// classifications ("River", "Water bodies", "RIVER WATER CHANNEL AREA") are
// dropped — only genuinely specific names (e.g. "River Palavaru") survive.
func riverSegmentName(f Feature) string {
	name := strings.TrimSpace(f.Str("discr_l2"))
	switch strings.ToLower(name) {
	case "", "river", "water bodies", "canal", "stream":
		return ""
	}
	return name
}
