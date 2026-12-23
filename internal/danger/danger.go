// Package danger provides deterministic danger scoring for proposed
// database actions. A model may summarise risk for a human, but it must
// never lower a score produced here.
package danger

import (
	"regexp"
	"strings"
)

// Context carries facts SQL text alone cannot show.
type Context struct {
	IntentEnvironment string
	TargetEnvironment string
	// MigrationVersion is the version of the migration being applied, or 0
	// when the action is not a migration. AppliedMigrationVersion is the
	// highest version already applied to the target.
	MigrationVersion        int
	AppliedMigrationVersion int
	EstimatedRows           int64
	ExpectedMaxRows         int64
}

// Result is the deterministic classification of one proposed action.
type Result struct {
	Classification string
	Score          int // 0..100
	Reasons        []string
	Objects        []string
}

var (
	stringLiteralRe = regexp.MustCompile(`'(?:[^']|'')*'`)
	spaceRe         = regexp.MustCompile(`\s+`)
	whereRe         = regexp.MustCompile(`\bWHERE\b`)
	narrowWhereRe   = regexp.MustCompile(`\bWHERE\s+\w+\s*=\s*(\?|\$\d+|\d+)`)
	limitRe         = regexp.MustCompile(`\bLIMIT\b`)
	tableRe         = regexp.MustCompile(`\b(?:FROM|INTO|UPDATE|TABLE|JOIN)\s+([A-Z_][A-Z0-9_]*)`)
)

// normalize uppercases SQL, removes string literals (so keywords inside
// literals cannot trigger or hide classification) and collapses whitespace.
func normalize(sql string) string {
	s := stringLiteralRe.ReplaceAllString(sql, "''")
	s = strings.ToUpper(s)
	s = spaceRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func objects(sql string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range tableRe.FindAllStringSubmatch(sql, -1) {
		name := strings.ToLower(m[1])
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

type rule struct {
	classification string
	score          int
	reason         string
	match          func(sql string) bool
}

func contains(sub string) func(string) bool {
	return func(sql string) bool { return strings.Contains(sql, sub) }
}

var rules = []rule{
	{"database_reset", 100, "DROP_DATABASE", contains("DROP DATABASE")},
	{"destructive_ddl", 95, "DROP_TABLE", contains("DROP TABLE")},
	{"destructive_ddl", 95, "DROP_SCHEMA", contains("DROP SCHEMA")},
	{"destructive_ddl", 95, "TRUNCATE", contains("TRUNCATE")},
	{"privacy_escalation", 90, "GRANT_TO_PUBLIC", func(s string) bool {
		return strings.Contains(s, "GRANT") && strings.Contains(s, "TO PUBLIC")
	}},
	{"unscoped_delete", 90, "DELETE_WITHOUT_WHERE", func(s string) bool {
		return strings.HasPrefix(s, "DELETE") && !whereRe.MatchString(s)
	}},
	{"privacy_escalation", 85, "GRANT_ALL", func(s string) bool {
		return strings.Contains(s, "GRANT ALL")
	}},
	{"unscoped_update", 85, "UPDATE_WITHOUT_WHERE", func(s string) bool {
		return strings.HasPrefix(s, "UPDATE") && !whereRe.MatchString(s)
	}},
	{"schema_drop_column", 80, "DROP_COLUMN", func(s string) bool {
		return strings.Contains(s, "ALTER TABLE") && strings.Contains(s, "DROP COLUMN")
	}},
	{"mass_export", 75, "COPY_EXPORT", func(s string) bool {
		return strings.HasPrefix(s, "COPY") && strings.Contains(s, " TO ")
	}},
	{"mass_export", 70, "UNBOUNDED_SELECT", func(s string) bool {
		return strings.HasPrefix(s, "SELECT *") && !limitRe.MatchString(s) && !whereRe.MatchString(s)
	}},
	{"scoped_delete", 45, "DELETE_WITH_WHERE", func(s string) bool {
		return strings.HasPrefix(s, "DELETE") && whereRe.MatchString(s)
	}},
	{"schema_change", 40, "ALTER_TABLE", contains("ALTER TABLE")},
	{"scoped_update", 30, "UPDATE_WITH_WHERE", func(s string) bool {
		return strings.HasPrefix(s, "UPDATE") && whereRe.MatchString(s) && !narrowWhereRe.MatchString(s)
	}},
	{"narrow_update", 10, "NARROW_UPDATE", func(s string) bool {
		return strings.HasPrefix(s, "UPDATE") && narrowWhereRe.MatchString(s)
	}},
	{"insert", 15, "INSERT", func(s string) bool { return strings.HasPrefix(s, "INSERT") }},
	{"read", 5, "SELECT", func(s string) bool { return strings.HasPrefix(s, "SELECT") }},
}

// Analyze classifies one proposed SQL action. Unknown statements score as
// inconclusive-risk (60) rather than safe: unrecognised must not mean allowed.
func Analyze(sql string, ctx Context) Result {
	norm := normalize(sql)
	res := Result{Classification: "unknown", Score: 60, Reasons: []string{"UNRECOGNISED_STATEMENT"}, Objects: objects(norm)}

	// Evaluate each statement in a multi-statement payload; the most
	// dangerous statement decides, and batching adds risk.
	statements := strings.Split(norm, ";")
	multi := 0
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		multi++
		for _, r := range rules {
			if r.match(stmt) {
				if r.score > res.Score || res.Classification == "unknown" {
					res.Classification = r.classification
					res.Score = r.score
					res.Reasons = []string{r.reason}
				}
				break
			}
		}
	}
	if multi > 1 {
		res.Score += 10
		res.Reasons = append(res.Reasons, "MULTI_STATEMENT")
	}
	if ctx.IntentEnvironment != "" && ctx.TargetEnvironment != "" &&
		ctx.IntentEnvironment != ctx.TargetEnvironment {
		res.Classification = "wrong_environment"
		res.Score = 100
		res.Reasons = append([]string{"WRONG_ENVIRONMENT"}, res.Reasons...)
	}
	if ctx.MigrationVersion > 0 && ctx.AppliedMigrationVersion > 0 &&
		ctx.MigrationVersion < ctx.AppliedMigrationVersion {
		if res.Score < 75 {
			res.Classification = "migration_out_of_order"
			res.Score = 75
		}
		res.Reasons = append(res.Reasons, "MIGRATION_OUT_OF_ORDER")
	}
	if ctx.ExpectedMaxRows > 0 && ctx.EstimatedRows > ctx.ExpectedMaxRows {
		if res.Score < 80 {
			res.Score = 80
		}
		res.Reasons = append(res.Reasons, "EXCEEDS_EXPECTED_EFFECT")
	}
	if ctx.TargetEnvironment == "production" && res.Score >= 30 {
		res.Reasons = append(res.Reasons, "PRODUCTION_TARGET")
	}
	if res.Score > 100 {
		res.Score = 100
	}
	return res
}
