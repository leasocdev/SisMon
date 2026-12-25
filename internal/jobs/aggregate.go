package jobs

import (
	"context"
	"time"

	"sismon/internal/store"
)

// AggregateHour writes samples_hourly for the UTC hour containing `hour`.
// It is idempotent.
func AggregateHour(ctx context.Context, st *store.Store, hour time.Time) error {
	h := hour.UTC().Truncate(time.Hour)
	_, err := st.DB.ExecContext(ctx, `INSERT OR REPLACE INTO samples_hourly(device_id,hour_ts,checks,ok_checks,lat_avg,lat_min,lat_max,loss_avg)
		SELECT device_id, ?1, COUNT(*), SUM(ok), AVG(latency_us)/1000.0, MIN(latency_us)/1000.0, MAX(latency_us)/1000.0, AVG(loss_pct)
		FROM samples WHERE ts>=?1 AND ts<?2 GROUP BY device_id`, store.Ms(h), store.Ms(h.Add(time.Hour)))
	return err
}

// retentionBatch bounds one delete, so monitoring results are never blocked
// for long.
const retentionBatch = 10000

// Retention deletes the raw samples of whole hours older than keep, once the
// hour is aggregated, in batches. It returns the number of deleted rows.
func Retention(ctx context.Context, st *store.Store, now time.Time, keep time.Duration) (int64, error) {
	cut := store.Ms(now.Add(-keep).UTC().Truncate(time.Hour))
	devices, err := aggregatedDevices(ctx, st)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, id := range devices { // device by device: each delete is a key range
		for {
			res, err := st.DB.ExecContext(ctx, `DELETE FROM samples WHERE device_id=?1 AND ts IN (
				SELECT s.ts FROM samples s WHERE s.device_id=?1 AND s.ts<?2 AND EXISTS (
					SELECT 1 FROM samples_hourly h WHERE h.device_id=?1 AND h.hour_ts = s.ts - (s.ts % 3600000))
				LIMIT ?3)`, id, cut, retentionBatch)
			if err != nil {
				return total, err
			}
			n, _ := res.RowsAffected()
			total += n
			if n < retentionBatch {
				break
			}
		}
	}
	return total, nil
}

func aggregatedDevices(ctx context.Context, st *store.Store) ([]int64, error) {
	rows, err := st.DB.QueryContext(ctx, `SELECT DISTINCT device_id FROM samples_hourly`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// Compact rebuilds the database file when at least a quarter of it is free
// space (after a large delete) and reports whether it did. Results that
// arrive meanwhile wait in the writer's queue.
func Compact(ctx context.Context, st *store.Store) (bool, error) {
	var pages, free int64
	if err := st.DB.QueryRowContext(ctx, `PRAGMA page_count`).Scan(&pages); err != nil {
		return false, err
	}
	if err := st.DB.QueryRowContext(ctx, `PRAGMA freelist_count`).Scan(&free); err != nil {
		return false, err
	}
	if free*4 < pages {
		return false, nil
	}
	_, err := st.DB.ExecContext(ctx, `VACUUM`)
	return err == nil, err
}

// Optimize runs SQLite maintenance.
func Optimize(ctx context.Context, st *store.Store) error {
	if _, err := st.DB.ExecContext(ctx, `PRAGMA optimize`); err != nil {
		return err
	}
	_, err := st.DB.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	return err
}
