package jobs

import "time"

// Rotate returns the backups to delete: of each kind made by the application
// itself (automatic, before a migration, before a restore) only the newest is
// kept. Manual backups are never returned.
func Rotate(all []BackupInfo, now time.Time) []BackupInfo {
	// A file dated in the future (the clock was wrong once) ranks last, or it
	// would push out every backup created from now on.
	limit := now.Add(24 * time.Hour).UnixMilli()
	newer := func(a, b BackupInfo) bool {
		if fa, fb := a.Created > limit, b.Created > limit; fa != fb {
			return fb
		}
		return a.Created > b.Created
	}
	best := map[string]BackupInfo{}
	for _, b := range all {
		if cur, ok := best[b.Kind]; !ok || newer(b, cur) {
			best[b.Kind] = b
		}
	}
	var remove []BackupInfo
	for _, b := range all {
		if b.Kind != "manual" && b.Name != best[b.Kind].Name {
			remove = append(remove, b)
		}
	}
	return remove
}
