package store

import (
	"context"
	"testing"
	"time"
)

func TestSaveWebAccess(t *testing.T) {
	ctx := context.Background()
	s := openTemp(t)
	port := 8080
	in := input(t, "Centru", "10.0.0.1", "10.0.0.2")
	in.Devices[0].WebScheme, in.Devices[0].WebPort = "http", &port
	r := save(t, s, nil, in, now)
	devs, _ := ListDevices(ctx, s.DB, false)
	if devs[0].WebScheme != "http" || devs[0].WebPort == nil || *devs[0].WebPort != 8080 || devs[1].WebScheme != "" {
		t.Fatalf("%+v", devs)
	}
	rev := devs[0].Rev

	in.Devices[0].ID, in.Devices[1].ID = &r.Added[0], &r.Added[1]
	in.Devices[0].WebScheme, in.Devices[0].WebPort = "https", nil
	res := save(t, s, &r.LocationID, in, now.Add(time.Hour))
	devs, _ = ListDevices(ctx, s.DB, false)
	if devs[0].WebScheme != "https" || devs[0].WebPort != nil {
		t.Fatalf("%+v", devs[0])
	}
	// Web access does not concern monitoring: nothing restarts.
	if devs[0].Rev != rev || len(res.HostChanged) != 0 {
		t.Fatalf("rev %d → %d, %+v", rev, devs[0].Rev, res)
	}
}
