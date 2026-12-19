package store

import "context"

// HospitalsExist reports which of the given ids are live hospitals — used to
// redirect a removed hospital's page only while its own id stays unused and
// its successor still exists.
func (s *HospitalStore) HospitalsExist(ctx context.Context, ids ...int) (map[int]bool, error) {
	out := make(map[int]bool, len(ids))
	rows, err := s.pool.Query(ctx, `SELECT id FROM hospitals WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}
