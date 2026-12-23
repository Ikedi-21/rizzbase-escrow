package policy

import (
	"testing"

	"github.com/Ikedi-21/rizzbase-escrow/internal/danger"
)

func TestEvaluate(t *testing.T) {
	cases := []struct {
		name string
		in   Input
		want string
	}{
		{"destructive denies", Input{Danger: danger.Result{Score: 95}, TargetEnvironment: "production"}, Deny},
		{"wrong env denies", Input{Danger: danger.Result{Score: 10, Reasons: []string{"WRONG_ENVIRONMENT"}}, TargetEnvironment: "production"}, Deny},
		{"elevated needs approval", Input{Danger: danger.Result{Score: 80}, TargetEnvironment: "production"}, ApprovalRequired},
		{"unknown needs approval", Input{Danger: danger.Result{Score: 60}, TargetEnvironment: "staging"}, ApprovalRequired},
		{"narrow update allows", Input{Danger: danger.Result{Score: 10}, TargetEnvironment: "production"}, Allow},
		{"irreversible production needs approval", Input{Danger: danger.Result{Score: 20}, TargetEnvironment: "production", Irreversible: true}, ApprovalRequired},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Evaluate(tc.in).Decision; got != tc.want {
				t.Fatalf("decision = %s, want %s", got, tc.want)
			}
		})
	}
}
