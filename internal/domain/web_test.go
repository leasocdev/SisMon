package domain

import (
	"errors"
	"testing"

	"sismon/internal/apperr"
	"sismon/internal/settings"
)

func TestWebURL(t *testing.T) {
	port := func(p int) *int { return &p }
	for _, c := range []struct {
		host, scheme string
		port         *int
		want         string
	}{
		{"10.0.0.1", "", nil, ""},
		{"10.0.0.1", "", port(80), ""},
		{"10.0.0.1", "http", nil, "http://10.0.0.1"},
		{"10.0.0.1", "https", nil, "https://10.0.0.1"},
		{"camera.local", "http", port(8080), "http://camera.local:8080"},
		{"fd00::1", "http", nil, "http://[fd00::1]"},
		{"fd00::1", "https", port(8443), "https://[fd00::1]:8443"},
	} {
		if got := WebURL(c.host, c.scheme, c.port); got != c.want {
			t.Errorf("%+v: %q", c, got)
		}
	}
}

func TestNormalizeWebAccess(t *testing.T) {
	try := func(scheme string, port *int) (DeviceInput, error) {
		in := LocationInput{Name: "A", Devices: []DeviceInput{{Name: "R", Host: "10.0.0.1", Primary: true, WebScheme: scheme, WebPort: port}}}
		err := in.Normalize(settings.Defaults())
		return in.Devices[0], err
	}
	p := func(v int) *int { return &v }
	if d, err := try("", p(8080)); err != nil || d.WebPort != nil {
		t.Fatalf("off must drop the port: %+v %v", d, err)
	}
	if d, err := try("https", p(65535)); err != nil || *d.WebPort != 65535 {
		t.Fatalf("%+v %v", d, err)
	}
	var e *apperr.Error
	for _, bad := range []int{0, -1, 65536} {
		if _, err := try("http", p(bad)); !errors.As(err, &e) || e.Field != "devices.0.web_port" {
			t.Fatalf("port %d: %v", bad, err)
		}
	}
	for _, bad := range []string{"javascript", "ftp", "HTTP"} {
		if _, err := try(bad, nil); !errors.As(err, &e) || e.Field != "devices.0.web_scheme" {
			t.Fatalf("scheme %q: %v", bad, err)
		}
	}
}
