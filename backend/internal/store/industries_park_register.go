package store

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ParkRegisterInput is one row of the official SIPCOT park register.
type ParkRegisterInput struct {
	SlNo             int
	Name             string
	SourceDistrict   string
	LGDCode          int
	TotalExtentAcres float64
	SEZAcres         *float64
}

// ParseParkRegisterCSV reads the embedded register (sl_no, name,
// source_district, lgd_code, total_extent_acres, sez_acres). A blank
// sez_acres means the park has no SEZ, not an unknown.
func ParseParkRegisterCSV(raw []byte) ([]ParkRegisterInput, error) {
	r := csv.NewReader(bytes.NewReader(raw))
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	cols := headerMap(head)
	if err := requireColumns(cols, "park register csv", "sl_no", "name", "source_district", "lgd_code", "total_extent_acres", "sez_acres"); err != nil {
		return nil, err
	}
	out := []ParkRegisterInput{}
	seen := map[int]bool{}
	for line := 2; ; line++ {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		sl, err := strconv.Atoi(strings.TrimSpace(row[cols["sl_no"]]))
		if err != nil || sl <= 0 || seen[sl] {
			return nil, fmt.Errorf("park register csv line %d: invalid or duplicate sl_no", line)
		}
		seen[sl] = true
		lgd, err := strconv.Atoi(strings.TrimSpace(row[cols["lgd_code"]]))
		if err != nil {
			return nil, fmt.Errorf("park register csv line %d: lgd_code: %w", line, err)
		}
		name := strings.TrimSpace(row[cols["name"]])
		if name == "" {
			return nil, fmt.Errorf("park register csv line %d: name is required", line)
		}
		extent, err := strconv.ParseFloat(strings.TrimSpace(row[cols["total_extent_acres"]]), 64)
		if err != nil || extent < 0 {
			return nil, fmt.Errorf("park register csv line %d: total_extent_acres is required", line)
		}
		sez, err := parseOptionalFloat(row[cols["sez_acres"]])
		if err != nil {
			return nil, fmt.Errorf("park register csv line %d: sez_acres: %w", line, err)
		}
		out = append(out, ParkRegisterInput{SlNo: sl, Name: name, SourceDistrict: strings.TrimSpace(row[cols["source_district"]]), LGDCode: lgd, TotalExtentAcres: extent, SEZAcres: sez})
	}
	return out, nil
}

// ImportParkRegister replaces the source's register with the given rows
// (idempotent: same rows → same table), inside one transaction.
func (s *IndustryStore) ImportParkRegister(ctx context.Context, source IndustrySourceInput, inputs []ParkRegisterInput, sourcePage string) error {
	sourceID, err := s.UpsertSource(ctx, source)
	if err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	keep := make([]int, 0, len(inputs))
	for _, in := range inputs {
		_, err := tx.Exec(ctx, `INSERT INTO industrial_park_register
			(source_id,sl_no,name,district_id,source_district,total_extent_acres,sez_acres,source_page,updated_at)
			VALUES($1,$2,$3,(SELECT id FROM districts WHERE lgd_code=$4),$5,$6,$7,$8,now())
			ON CONFLICT(source_id,sl_no) DO UPDATE SET name=EXCLUDED.name,
			 district_id=COALESCE(EXCLUDED.district_id,industrial_park_register.district_id),
			 source_district=EXCLUDED.source_district,total_extent_acres=EXCLUDED.total_extent_acres,
			 sez_acres=EXCLUDED.sez_acres,source_page=EXCLUDED.source_page,updated_at=now()`,
			sourceID, in.SlNo, in.Name, in.LGDCode, in.SourceDistrict, in.TotalExtentAcres, in.SEZAcres, sourcePage)
		if err != nil {
			return err
		}
		keep = append(keep, in.SlNo)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM industrial_park_register WHERE source_id=$1 AND NOT (sl_no = ANY($2))`, sourceID, keep); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
