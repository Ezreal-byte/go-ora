package configurations

import "testing"

func TestParseConfigNewPasswordOption(t *testing.T) {
	for _, key := range []string{"NEW PASSWORD", "NEW_PASSWORD", "NEWPASSWORD", "new_password"} {
		dsn := "oracle://scott:oldpass@127.0.0.1:1521/FREEPDB1?" + key + "=NewPass123"
		cfg, err := ParseConfig(dsn)
		if err != nil {
			t.Fatalf("ParseConfig failed for key %q: %v", key, err)
		}
		if cfg.NewPassword != "NewPass123" {
			t.Fatalf("key %q: got NewPassword=%q, want %q", key, cfg.NewPassword, "NewPass123")
		}
	}
}
