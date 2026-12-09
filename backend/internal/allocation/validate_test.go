package allocation

import (
	"errors"
	"testing"
)

func validRule() Rule {
	return Rule{
		ID:          "rule-1",
		Name:        "Personal Savings",
		Category:    "savings",
		Type:        "percentage",
		Value:       3000,
		Priority:    1,
		Destination: "savings-account",
		Enabled:     true,
	}
}

func TestValidRule(t *testing.T) {
	rule := validRule()

	if err := rule.Validate(); err != nil {
		t.Fatalf("expected valid rule, got error: %v", err)
	}
}

func TestInvalidRule(t *testing.T) {
	tests := []struct {
		name string
		rule Rule
		want error
	}{
		{
			name: "missing fields",
			rule: Rule{},
			want: ErrMissingFields,
		},
		{
			name: "invalid type",
			rule: func() Rule {
				r := validRule()
				r.Type = "unknown"
				return r
			}(),
			want: ErrInvalidType,
		},
		{
			name: "zero value",
			rule: func() Rule {
				r := validRule()
				r.Value = 0
				return r
			}(),
			want: ErrInvalidValue,
		},
		{
			name: "percentage over 100",
			rule: func() Rule {
				r := validRule()
				r.Value = 10001
				return r
			}(),
			want: ErrInvalidPercentage,
		},
		{
			name: "invalid priority",
			rule: func() Rule {
				r := validRule()
				r.Priority = 0
				return r
			}(),
			want: ErrInvalidPriority,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rule.Validate()

			if !errors.Is(err, tt.want) {
				t.Fatalf("expected error %v, got %v", tt.want, err)
			}
		})
	}
}
