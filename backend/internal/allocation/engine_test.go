package allocation

import "testing"

func TestCalculatePriorityAndShortfall(t *testing.T) {
	rules := []Rule{
		{
			ID: "rule-2", Name: "House Rent",
			Category: "bills", Type: "fixed",
			Value: 5000000, Priority: 2,
			Destination: "rent-account", Enabled: true,
		},
		{
			ID: "rule-1", Name: "Personal Savings",
			Category: "savings", Type: "fixed",
			Value: 8000000, Priority: 1,
			Destination: "savings-account", Enabled: true,
		},
	}

	result, err := Calculate(10000000, rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(result.Results))
	}

	if result.Results[0].RuleID != "rule-1" {
		t.Fatal("higher-priority rule should be processed first")
	}

	if result.Results[0].AllocatedKobo != 8000000 {
		t.Fatalf("expected 8000000 allocated, got %d", result.Results[0].AllocatedKobo)
	}

	if result.Results[1].AllocatedKobo != 2000000 {
		t.Fatalf("expected partial allocation of 2000000, got %d", result.Results[1].AllocatedKobo)
	}

	if result.Results[1].ShortfallKobo != 3000000 {
		t.Fatalf("expected shortfall of 3000000, got %d", result.Results[1].ShortfallKobo)
	}

	if result.RemainingKobo != 0 {
		t.Fatalf("expected remaining balance 0, got %d", result.RemainingKobo)
	}
}

func TestPercentageUsesFullSalary(t *testing.T) {
	rules := []Rule{
		{
			ID: "rule-1", Name: "Savings",
			Category: "savings", Type: "percentage",
			Value: 3000, Priority: 1,
			Destination: "savings-account", Enabled: true,
		},
		{
			ID: "rule-2", Name: "Family Support",
			Category: "transfers", Type: "percentage",
			Value: 2000, Priority: 2,
			Destination: "family-account", Enabled: true,
		},
	}

	result, err := Calculate(10000000, rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Results[0].RequestedKobo != 3000000 {
		t.Fatalf("expected first request 3000000, got %d", result.Results[0].RequestedKobo)
	}

	if result.Results[1].RequestedKobo != 2000000 {
		t.Fatalf("expected second request 2000000, got %d", result.Results[1].RequestedKobo)
	}

	if result.TotalAllocated != 5000000 {
		t.Fatalf("expected total allocated 5000000, got %d", result.TotalAllocated)
	}
}

func TestDisabledRuleIsIgnored(t *testing.T) {
	rule := validRule()
	rule.Enabled = false

	result, err := Calculate(10000000, []Rule{rule})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Results) != 0 {
		t.Fatalf("expected no allocation results, got %d", len(result.Results))
	}

	if result.RemainingKobo != 10000000 {
		t.Fatalf("expected full salary to remain, got %d", result.RemainingKobo)
	}
}

func TestNegativeSalaryRejected(t *testing.T) {
	_, err := Calculate(-1, nil)

	if err != ErrInvalidSalary {
		t.Fatalf("expected ErrInvalidSalary, got %v", err)
	}
}
func TestCalculateMaximumInt64Percentage(t *testing.T) {
	maxSalary := int64(1<<63 - 1)

	rules := []Rule{
		{
			ID:          "full-allocation",
			Name:        "Full Allocation",
			Category:    "savings",
			Type:        "percentage",
			Value:       10000,
			Priority:    1,
			Destination: "savings-account",
			Enabled:     true,
		},
	}

	result, err := Calculate(maxSalary, rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Results[0].RequestedKobo != maxSalary {
		t.Fatalf("expected requested amount %d, got %d",
			maxSalary, result.Results[0].RequestedKobo)
	}

	if result.TotalAllocated != maxSalary {
		t.Fatalf("expected total allocation %d, got %d",
			maxSalary, result.TotalAllocated)
	}
}
