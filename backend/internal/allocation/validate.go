package allocation

import "errors"

var (
	ErrMissingFields      = errors.New("required fields are missing")
	ErrInvalidType        = errors.New("allocation type must be fixed or percentage")
	ErrInvalidValue       = errors.New("allocation value must be positive")
	ErrInvalidPercentage  = errors.New("percentage cannot exceed 10000 basis points")
	ErrInvalidPriority    = errors.New("priority must be positive")
)

func (r Rule) Validate() error {
	if r.ID == "" || r.Name == "" || r.Category == "" || r.Destination == "" {
		return ErrMissingFields
	}

	if r.Priority <= 0 {
		return ErrInvalidPriority
	}

	if r.Value <= 0 {
		return ErrInvalidValue
	}

	switch r.Type {
	case "fixed":
	case "percentage":
		if r.Value > 10000 {
			return ErrInvalidPercentage
		}
	default:
		return ErrInvalidType
	}

	return nil
}
