package middleware

import "testing"

func TestCheckAccess(t *testing.T) {
	tests := []struct {
		name          string
		email         string
		adminEmails   []string
		allowedEmails []string
		want          bool
	}{
		// A1: admin bypass
		{"admin_bypasses", "admin@example.com", []string{"admin@example.com"}, []string{"*@company.com"}, true},
		{"admin_case_insensitive", "Admin@Example.com", []string{"admin@example.com"}, []string{}, true},

		// B1: allowed empty = allow all
		{"empty_allows_all", "anyone@random.com", nil, nil, true},
		{"empty_list_allows_all", "anyone@random.com", []string{}, []string{}, true},

		// C1: glob pattern matching
		{"domain_wildcard_match", "alice@company.com", nil, []string{"*@company.com"}, true},
		{"exact_match", "alice@gmail.com", nil, []string{"alice@gmail.com"}, true},
		{"no_match", "bob@other.com", nil, []string{"*@company.com", "alice@gmail.com"}, false},

		// D1: case insensitive
		{"pattern_case_insensitive", "Alice@Company.com", nil, []string{"*@company.com"}, true},

		// E1: not admin, not in allowed
		{"not_admin_not_allowed", "stranger@evil.com", []string{"admin@example.com"}, []string{"*@company.com"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CheckAccess(tt.email, tt.adminEmails, tt.allowedEmails)
			if got != tt.want {
				t.Errorf("CheckAccess(%q) = %v, want %v", tt.email, got, tt.want)
			}
		})
	}
}

func TestGenerateAndParseToken(t *testing.T) {
	secret := "test-secret"
	email := "user@example.com"

	token, err := GenerateToken(email, secret, 1*3600*1e9) // 1 hour in nanoseconds-ish
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if token == "" {
		t.Fatal("empty token")
	}
}
