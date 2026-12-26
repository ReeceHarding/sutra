package auth

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/debrajrout/sutra/sdk/api"
)

func TestAllows(t *testing.T) {
	reader := &Identity{Namespace: "a", Role: api.RoleReader}
	admin := &Identity{Namespace: "a", Role: api.RoleAdmin}
	client := &Identity{Namespace: "a", Role: api.RoleClient}
	worker := &Identity{Namespace: "a", Role: api.RoleWorker}
	super := &Identity{Namespace: "*", Role: api.RoleAdmin}
	cases := []struct {
		id   *Identity
		ns   string
		need string
		want bool
	}{
		{reader, "a", "read", true},
		{reader, "b", "read", false},
		{reader, "a", api.RoleWorker, false},
		{reader, "a", api.RoleClient, false},
		{reader, "a", api.RoleAdmin, false},
		{admin, "a", api.RoleAdmin, true},
		{admin, "b", "read", false},
		{client, "a", api.RoleClient, true},
		{client, "a", api.RoleAdmin, false},
		{client, "a", api.RoleWorker, false},
		{worker, "a", api.RoleWorker, true},
		{worker, "a", api.RoleClient, false},
		{worker, "a", "read", true},
		{admin, "a", api.RoleWorker, true},
		{super, "zzz", api.RoleAdmin, true},
		{nil, "a", "read", false},
		{&Identity{Namespace: "a", Role: "unknown"}, "a", "read", false},
		{worker, "a", "", false},
		{super, "a", "unknown", false},
	}
	for i, c := range cases {
		if got := c.id.Allows(c.ns, c.need); got != c.want {
			t.Errorf("case %d: got %v want %v", i, got, c.want)
		}
	}
	if !super.SuperAdmin() || admin.SuperAdmin() {
		t.Error("SuperAdmin")
	}
}

func TestBearerKey(t *testing.T) {
	for header, want := range map[string]string{
		"Bearer sutra_Ab1": "sutra_Ab1",
		"bearer sutra_Ab1": "sutra_Ab1",
		"BEARER sutra_Ab1": "sutra_Ab1",
		"Basic sutra_Ab1":  "",
		"Bearersutra_Ab1":  "",
		"sutra_Ab1":        "",
		"Bearer ":          "",
		"Bearer":           "",
		"":                 "",
	} {
		if got := bearerKey(header); got != want {
			t.Errorf("bearerKey(%q) = %q, want %q", header, got, want)
		}
	}
}

func TestIdentifyWithoutKey(t *testing.T) {
	c := &Checker{}
	for _, header := range []string{"", "Bearer ", "Basic dXNlcg=="} {
		r := httptest.NewRequest("GET", "/api/v1/whoami", nil)
		r.Header.Set("Authorization", header)
		if _, err := c.Identify(r); !errors.Is(err, ErrNoKey) {
			t.Errorf("%q: got %v, want ErrNoKey", header, err)
		}
	}
}

func TestNewKey(t *testing.T) {
	k, p := NewKey()
	if len(k) != 46 || p != k[:12] || len(Hash(k)) != 32 {
		t.Fatalf("bad key %q %q", k, p)
	}
}
