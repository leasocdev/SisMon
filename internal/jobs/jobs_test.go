package jobs

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"sismon/internal/apperr"
	"sismon/internal/auth"
	"sismon/internal/domain"
	"sismon/internal/settings"
	"sismon/internal/store"
)

func setup(t *testing.T) (*store.Store, string) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(dir, "sismon.db"), store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	in := domain.LocationInput{Name: "Centru", Devices: []domain.DeviceInput{{Name: "R", Host: "10.0.0.1", Primary: true}}}
	in.Normalize(settings.Defaults())
	if _, err := st.SaveLocation(context.Background(), nil, in, time.Now()); err != nil {
		t.Fatal(err)
	}
	return st, dir
}

func count(t *testing.T, path, q string) int {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(q).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestBackupCreateExcludesSessions(t *testing.T) {
	st, dir := setup(t)
	auth.NewSessions(st).Create(context.Background(), time.Now())
	b := NewBackupService(st, dir, settings.NewHolder(settings.Defaults()))
	info, err := b.Create(context.Background(), "manual")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(info.Name, "-manual.db") || info.SizeBytes == 0 {
		t.Fatalf("%+v", info)
	}
	p := filepath.Join(b.Dir, info.Name)
	if count(t, p, `SELECT COUNT(*) FROM sessions`) != 0 || count(t, p, `SELECT COUNT(*) FROM locations`) != 1 {
		t.Fatal("backup content")
	}
	list, _ := b.List()
	if len(list) != 1 || list[0].Name != info.Name || list[0].Kind != "manual" {
		t.Fatalf("%+v", list)
	}
	f, got, err := b.Open(info.Name)
	if err != nil || got.Name != info.Name {
		t.Fatal(err)
	}
	f.Close()
	if _, _, err := b.Open(`..\sismon.db`); err == nil {
		t.Fatal("traversal accepted")
	}
	info2, err := b.Create(context.Background(), "manual")
	if err != nil || info2.Name == info.Name {
		t.Fatal("same-second backup must get a distinct name", err)
	}
}

func TestBackupCreatesNestedDir(t *testing.T) {
	st, dir := setup(t)
	b := NewBackupService(st, dir, settings.NewHolder(settings.Defaults()))
	b.Dir = filepath.Join(dir, "a", "b", "c")
	if _, err := b.Create(context.Background(), "auto"); err != nil {
		t.Fatal(err)
	}
}

func TestBackupSecondaryFailureIsWarning(t *testing.T) {
	st, dir := setup(t)
	s := settings.Defaults()
	blocker := filepath.Join(dir, "file")
	os.WriteFile(blocker, []byte("x"), 0o600)
	s.BackupSecondaryDir = filepath.Join(blocker, "sub") // parent is a file → cannot create
	b := NewBackupService(st, dir, settings.NewHolder(s))
	if _, err := b.Create(context.Background(), "auto"); err != nil {
		t.Fatal(err)
	}
	if b.Warning() == "" {
		t.Fatal("expected warning")
	}
	s.BackupSecondaryDir = filepath.Join(dir, "second")
	b2 := NewBackupService(st, dir, settings.NewHolder(s))
	info, _ := b2.Create(context.Background(), "auto")
	if _, err := os.Stat(filepath.Join(dir, "second", info.Name)); err != nil || b2.Warning() != "" {
		t.Fatal("secondary copy missing", err)
	}
}

func TestRotateKeepsNewestOfEachAutomaticKind(t *testing.T) {
	now := time.Date(2026, 11, 9, 3, 0, 0, 0, time.UTC)
	at := func(name, kind string, days int) BackupInfo {
		return BackupInfo{Name: name, Kind: kind, Created: now.AddDate(0, 0, days).UnixMilli()}
	}
	all := []BackupInfo{at("a0", "auto", 0), at("a1", "auto", -1), at("a40", "auto", -40),
		at("m1", "manual", -700), at("m2", "manual", -1),
		at("p1", "pre-migrate", -10), at("p2", "pre-migrate", -60), at("r1", "pre-restore", -5), at("r2", "pre-restore", -6)}
	var got []string
	for _, r := range Rotate(all, now) {
		got = append(got, r.Name)
	}
	sort.Strings(got)
	if strings.Join(got, ",") != "a1,a40,p2,r2" {
		t.Fatalf("removed %v", got)
	}
}

// A file dated in the future (the clock was wrong once) must not push out
// every backup created afterwards.
func TestRotateFutureDatedDoesNotWin(t *testing.T) {
	now := time.Date(2026, 11, 9, 3, 0, 0, 0, time.UTC)
	fresh := BackupInfo{Name: "fresh", Kind: "auto", Created: now.Add(time.Minute).UnixMilli()}
	future := BackupInfo{Name: "future", Kind: "auto", Created: now.AddDate(3, 0, 0).UnixMilli()}
	got := Rotate([]BackupInfo{future, fresh}, now)
	if len(got) != 1 || got[0].Name != "future" {
		t.Fatalf("removed %+v", got)
	}
	if got := Rotate([]BackupInfo{future}, now); len(got) != 0 {
		t.Fatalf("the only backup was removed: %+v", got)
	}
}

func TestBackupDelete(t *testing.T) {
	st, dir := setup(t)
	s := settings.Defaults()
	s.BackupSecondaryDir = filepath.Join(dir, "second")
	b := NewBackupService(st, dir, settings.NewHolder(s))
	info, err := b.Create(context.Background(), "manual")
	if err != nil {
		t.Fatal(err)
	}
	got, warning, err := b.Delete(info.Name)
	if err != nil || warning != "" || got.Name != info.Name || got.SizeBytes == 0 {
		t.Fatalf("%+v %q %v", got, warning, err)
	}
	for _, d := range []string{b.Dir, s.BackupSecondaryDir} {
		if _, err := os.Stat(filepath.Join(d, info.Name)); !os.IsNotExist(err) {
			t.Fatalf("still in %s: %v", d, err)
		}
	}
	var e *apperr.Error
	if _, _, err := b.Delete(info.Name); !errors.As(err, &e) || e.Status != 404 {
		t.Fatalf("second delete: %v", err)
	}
	for _, name := range []string{"../sismon.db", `..\sismon.db`, "sismon.db", ""} {
		if _, _, err := b.Delete(name); !errors.As(err, &e) || e.Status != 400 {
			t.Fatalf("%q: %v", name, err)
		}
	}
}

// The copy was never made (share offline at the time): deleting still works.
func TestBackupDeleteWithoutSecondaryCopy(t *testing.T) {
	st, dir := setup(t)
	s := settings.Defaults()
	s.BackupSecondaryDir = filepath.Join(dir, "missing")
	info, err := NewBackupService(st, dir, settings.NewHolder(settings.Defaults())).Create(context.Background(), "manual")
	if err != nil {
		t.Fatal(err)
	}
	if _, warning, err := NewBackupService(st, dir, settings.NewHolder(s)).Delete(info.Name); err != nil || warning != "" {
		t.Fatalf("%q %v", warning, err)
	}
}

func TestAggregateHour(t *testing.T) {
	st, _ := setup(t)
	h := time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 60; i++ {
		ok, lat := 1, any((i+1)*1000)
		if i < 6 {
			ok, lat = 0, nil
		}
		st.DB.Exec(`INSERT INTO samples(device_id,ts,ok,latency_us,loss_pct) VALUES(1,?,?,?,?)`, h.Add(time.Duration(i)*time.Minute).UnixMilli(), ok, lat, float64(100*(1-ok)))
	}
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if err := AggregateHour(ctx, st, h.Add(17*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	var checks, okc, rows int
	var mn, mx float64
	st.DB.QueryRow(`SELECT COUNT(*),SUM(checks),SUM(ok_checks),MIN(lat_min),MAX(lat_max) FROM samples_hourly`).Scan(&rows, &checks, &okc, &mn, &mx)
	if rows != 1 || checks != 60 || okc != 54 || mn != 7 || mx != 60 {
		t.Fatalf("rows %d checks %d ok %d min %v max %v", rows, checks, okc, mn, mx)
	}
}

func TestRetentionOnlyAggregated(t *testing.T) {
	st, _ := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 9, 4, 0, 0, 0, time.UTC)
	old1 := now.Add(-100 * 24 * time.Hour).Truncate(time.Hour)
	old2 := old1.Add(time.Hour)
	recent := now.Add(-time.Hour)
	for _, ts := range []time.Time{old1, old1.Add(time.Minute), old2, recent} {
		st.DB.Exec(`INSERT INTO samples(device_id,ts,ok,latency_us,loss_pct) VALUES(1,?,1,1000,0)`, ts.UnixMilli())
	}
	AggregateHour(ctx, st, old1)
	n, err := Retention(ctx, st, now, 90*24*time.Hour)
	if err != nil || n != 2 {
		t.Fatal(n, err)
	}
	var left int
	st.DB.QueryRow(`SELECT COUNT(*) FROM samples`).Scan(&left)
	if left != 2 {
		t.Fatal(left)
	}
	if err := Optimize(ctx, st); err != nil {
		t.Fatal(err)
	}
}

// Only whole hours are deleted, so statistics never count an hour twice.
func TestRetentionDeletesWholeHours(t *testing.T) {
	st, _ := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 20, 4, 30, 0, 0, time.UTC)
	edge := now.Add(-SamplesRetention).Truncate(time.Hour) // 04:00, 14 days ago
	for _, ts := range []time.Time{edge.Add(-time.Minute), edge.Add(time.Minute), edge.Add(40 * time.Minute)} {
		st.DB.Exec(`INSERT INTO samples(device_id,ts,ok,latency_us,loss_pct) VALUES(1,?,1,1000,0)`, ts.UnixMilli())
	}
	AggregateHour(ctx, st, edge.Add(-time.Hour))
	AggregateHour(ctx, st, edge)
	if n, err := Retention(ctx, st, now, SamplesRetention); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if SamplesRetention != 14*24*time.Hour {
		t.Fatal(SamplesRetention)
	}
}

// Retention works in batches and over several devices.
func TestRetentionThenCompactShrinksFile(t *testing.T) {
	st, _ := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 20, 4, 0, 0, 0, time.UTC)
	tx, _ := st.DB.Begin()
	for d := 1; d <= 3; d++ {
		for i := 0; i < 30*1440; i++ {
			tx.Exec(`INSERT INTO samples(device_id,ts,ok,latency_us,loss_pct) VALUES(?,?,1,12345,0)`, d, now.Add(-time.Duration(i+1)*time.Minute).UnixMilli())
		}
	}
	tx.Exec(`INSERT INTO samples_hourly SELECT device_id, ts-ts%3600000, COUNT(*), SUM(ok), AVG(latency_us)/1000.0, MIN(latency_us)/1000.0, MAX(latency_us)/1000.0, AVG(loss_pct) FROM samples GROUP BY 1,2`)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if done, err := Compact(ctx, st); err != nil || done {
		t.Fatalf("compacted a full database: %v %v", done, err)
	}
	Optimize(ctx, st)
	size := func() int64 {
		fi, err := os.Stat(st.Path)
		if err != nil {
			t.Fatal(err)
		}
		return fi.Size()
	}
	before := size()
	n, err := Retention(ctx, st, now, SamplesRetention)
	if err != nil || n != 3*16*1440 {
		t.Fatal(n, err)
	}
	if done, err := Compact(ctx, st); err != nil || !done {
		t.Fatalf("not compacted: %v %v", done, err)
	}
	if err := Optimize(ctx, st); err != nil {
		t.Fatal(err)
	}
	if after := size(); after > before*6/10 {
		t.Fatalf("%d → %d bytes", before, after)
	}
	var left int
	st.DB.QueryRow(`SELECT COUNT(*) FROM samples`).Scan(&left)
	if left != 3*14*1440 {
		t.Fatal(left)
	}
}

func TestRunnerBackupRetryAfterFailure(t *testing.T) {
	st, dir := setup(t)
	set := settings.NewHolder(settings.Defaults())
	b := NewBackupService(st, dir, set)
	var reports []string
	r := NewRunner(st, set, b, auth.NewSessions(st), func(last *int64, msg string) { reports = append(reports, msg) })
	calls := 0
	r.backupFn = func(context.Context) (BackupInfo, error) { calls++; return BackupInfo{}, errors.New("disc plin") }
	day := time.Date(2026, 11, 9, 1, 0, 0, 0, r.Zone) // before backup hour
	ctx := context.Background()
	r.tickBackup(ctx, day)
	if calls != 0 {
		t.Fatal("backup before the configured hour")
	}
	at3 := time.Date(2026, 11, 9, 3, 0, 30, 0, r.Zone)
	r.tickBackup(ctx, at3)
	r.tickBackup(ctx, at3.Add(10*time.Minute))
	if calls != 1 || len(reports) != 1 || !strings.Contains(reports[0], "disc plin") {
		t.Fatalf("calls %d reports %v", calls, reports)
	}
	r.backupFn = func(ctx context.Context) (BackupInfo, error) { calls++; return b.Create(ctx, "auto") }
	r.tickBackup(ctx, at3.Add(61*time.Minute))
	r.tickBackup(ctx, at3.Add(70*time.Minute))
	if calls != 2 || reports[len(reports)-1] != "" {
		t.Fatalf("calls %d reports %v", calls, reports)
	}
}

// Review fix: copies in the secondary directory follow the same rotation.
func TestRotateAllIncludesSecondary(t *testing.T) {
	st, dir := setup(t)
	s := settings.Defaults()
	s.BackupSecondaryDir = filepath.Join(dir, "second")
	b := NewBackupService(st, dir, settings.NewHolder(s))
	now := time.Date(2026, 11, 9, 3, 0, 0, 0, Zone)
	for _, d := range []string{b.Dir, s.BackupSecondaryDir} {
		os.MkdirAll(d, 0o750)
		for i := 0; i < 60; i++ {
			name := "sismon-" + now.AddDate(0, 0, -i).Format("20060102-150405") + "-auto.db"
			os.WriteFile(filepath.Join(d, name), []byte("x"), 0o600)
		}
	}
	if err := b.RotateAll(now); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{b.Dir, s.BackupSecondaryDir} {
		entries, _ := os.ReadDir(d)
		if len(entries) != 1 || entries[0].Name() != "sismon-20261109-030000-auto.db" {
			t.Fatalf("%s: %d files after rotation", d, len(entries))
		}
	}
}

// Review fix: an hour is aggregated only once it ended at least 5 minutes ago,
// so results flushed late still land in it.
func TestRunnerAggregatesOnlySettledHours(t *testing.T) {
	st, dir := setup(t)
	set := settings.NewHolder(settings.Defaults())
	r := NewRunner(st, set, NewBackupService(st, dir, set), auth.NewSessions(st), nil)
	now := time.Date(2026, 11, 9, 11, 2, 0, 0, time.UTC)
	r.tickAggregate(context.Background(), now)
	if want := time.Date(2026, 11, 9, 9, 0, 0, 0, time.UTC); !r.lastAgg.Equal(want) {
		t.Fatalf("aggregated up to %v, want %v", r.lastAgg, want)
	}
	r.tickAggregate(context.Background(), now.Add(4*time.Minute)) // 11:06
	if want := time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC); !r.lastAgg.Equal(want) {
		t.Fatalf("aggregated up to %v, want %v", r.lastAgg, want)
	}
}
