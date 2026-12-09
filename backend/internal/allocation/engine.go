package allocation

import (
	"errors"
	"sort"
)

var ErrInvalidSalary = errors.New("salary cannot be negative")

type Result struct {
	RuleID        string `json:"ruleId"`
	Name          string `json:"name"`
	RequestedKobo int64  `json:"requestedKobo"`
	AllocatedKobo int64  `json:"allocatedKobo"`
	ShortfallKobo int64  `json:"shortfallKobo"`
	Priority      int    `json:"priority"`
}

type Distribution struct {
	SalaryKobo     int64    `json:"salaryKobo"`
	TotalAllocated int64    `json:"totalAllocatedKobo"`
	RemainingKobo  int64    `json:"remainingKobo"`
	Results        []Result `json:"results"`
}

func percentageAmount(salary, basisPoints int64) int64 {
	whole := salary / 10000
	remainder := salary % 10000

	return whole*basisPoints + (remainder*basisPoints+5000)/10000
}

func Calculate(salary int64, rules []Rule) (Distribution, error) {
	if salary < 0 {
		return Distribution{}, ErrInvalidSalary
	}

	// Copy the rules so sorting does not change the caller's slice.
	ordered := make([]Rule, 0, len(rules))

	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}

		if err := rule.Validate(); err != nil {
			return Distribution{}, err
		}

		ordered = append(ordered, rule)
	}

	// Lower priority number means higher priority.
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].Priority < ordered[j].Priority
	})

	distribution := Distribution{
		SalaryKobo: salary,
		Results:    make([]Result, 0, len(ordered)),
	}

	remaining := salary

	for _, rule := range ordered {
		var requested int64

		switch rule.Type {
		case "fixed":
			requested = rule.Value

		case "percentage":
			// Calculate percentage against the original salary,
			// not the remaining balance.
			requested = percentageAmount(salary, rule.Value)
		}

		allocated := requested
		if allocated > remaining {
			allocated = remaining
		}

		shortfall := requested - allocated

		distribution.Results = append(distribution.Results, Result{
			RuleID:        rule.ID,
			Name:          rule.Name,
			RequestedKobo: requested,
			AllocatedKobo: allocated,
			ShortfallKobo: shortfall,
			Priority:      rule.Priority,
		})

		distribution.TotalAllocated += allocated
		remaining -= allocated
	}

	distribution.RemainingKobo = remaining

	return distribution, nil
}
