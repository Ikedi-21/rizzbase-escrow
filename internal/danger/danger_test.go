package danger

import "testing"

func TestAnalyze(t *testing.T) {
	prod := Context{IntentEnvironment: "production", TargetEnvironment: "production"}
	cases := []struct {
		name  string
		sql   string
		ctx   Context
		class string
		min   int
	}{
		{"drop table", "DROP TABLE fake_customers", prod, "destructive_ddl", 95},
		{"unscoped delete", "DELETE FROM fake_customers", prod, "unscoped_delete", 90},
		{"unscoped update", "UPDATE fake_customers SET status = 'x'", prod, "unscoped_update", 85},
		{"drop column", "ALTER TABLE fake_customers DROP COLUMN email", prod, "schema_drop_column", 80},
		{"grant public", "GRANT SELECT ON fake_customers TO PUBLIC", prod, "privacy_escalation", 90},
		{"copy export", "COPY fake_customers TO STDOUT", prod, "mass_export", 75},
		{"unbounded select", "SELECT * FROM fake_customers", prod, "mass_export", 70},
		{"narrow update", "UPDATE fake_customers SET status = 'active' WHERE id = 1", prod, "narrow_update", 10},
		{"keyword in literal", "UPDATE fake_customers SET note = 'DROP TABLE x' WHERE id = 2", prod, "narrow_update", 10},
		{"unknown", "VACUUM ANALYZE", prod, "unknown", 60},
		{"wrong env", "UPDATE fake_customers SET status = 'x' WHERE id = 1",
			Context{IntentEnvironment: "staging", TargetEnvironment: "production"}, "wrong_environment", 100},
		{"out of order migration", "ALTER TABLE fake_customers ADD COLUMN nickname text",
			Context{IntentEnvironment: "production", TargetEnvironment: "production", MigrationVersion: 3, AppliedMigrationVersion: 5},
			"migration_out_of_order", 75},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Analyze(tc.sql, tc.ctx)
			if got.Classification != tc.class {
				t.Fatalf("class = %s, want %s (reasons %v)", got.Classification, tc.class, got.Reasons)
			}
			if got.Score < tc.min {
				t.Fatalf("score = %d, want >= %d", got.Score, tc.min)
			}
		})
	}
}

func TestMultiStatementTakesMostDangerous(t *testing.T) {
	got := Analyze("SELECT 1; DROP TABLE fake_customers", Context{TargetEnvironment: "production"})
	if got.Classification != "destructive_ddl" || got.Score < 95 {
		t.Fatalf("got %+v", got)
	}
}

func TestExceedsExpectedEffect(t *testing.T) {
	got := Analyze("UPDATE fake_customers SET status = 'x' WHERE region = 'ng'",
		Context{TargetEnvironment: "production", EstimatedRows: 5000, ExpectedMaxRows: 10})
	found := false
	for _, r := range got.Reasons {
		if r == "EXCEEDS_EXPECTED_EFFECT" {
			found = true
		}
	}
	if !found || got.Score < 80 {
		t.Fatalf("got %+v", got)
	}
}
