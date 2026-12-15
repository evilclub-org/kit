package evil

import (
	"net/http/httptest"
	"testing"
)

func TestUserFrom(t *testing.T) {
	cases := []struct {
		handle, role string
		want         User
	}{
		{"", "", User{}},
		{"", "admin", User{}}, // a role without a handle is nobody
		{"nyx", "", User{"nyx", RoleMember}},
		{"@nyx ", "member", User{"nyx", RoleMember}},
		{"axolotl", "admin", User{"axolotl", RoleAdmin}},
		{"nyx", "superuser", User{"nyx", RoleMember}}, // unknown roles are members
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		if c.handle != "" {
			r.Header.Set(HeaderHandle, c.handle)
		}
		if c.role != "" {
			r.Header.Set(HeaderRole, c.role)
		}
		if got := UserFrom(r); got != c.want {
			t.Errorf("UserFrom(%q, %q) = %+v, want %+v", c.handle, c.role, got, c.want)
		}
	}
	if (User{}).LoggedIn() || (User{Role: RoleAdmin}).IsAdmin() {
		t.Error("anonymous user counts as logged in or admin")
	}
}

func TestBaseAndEnv(t *testing.T) {
	t.Setenv("BASE_PATH", "/events/chess/")
	if Base() != "/events/chess" {
		t.Errorf("Base() = %q", Base())
	}
	t.Setenv("BASE_PATH", "")
	if Base() != "" {
		t.Errorf("empty Base() = %q", Base())
	}
	t.Setenv("KIT_TEST", "")
	if Env("KIT_TEST", "def") != "def" {
		t.Error("empty env not defaulted")
	}
}

func TestHealthcheckFailsWithNoServer(t *testing.T) {
	if Healthcheck(":1") != 1 {
		t.Error("healthcheck passed with nothing listening")
	}
}
