package domain

import "errors"

type ErrorCode string

const (
	ErrInvalidState       ErrorCode = "invalid_state"
	ErrInvalidCrop        ErrorCode = "invalid_crop"
	ErrInvalidObservation ErrorCode = "invalid_observation"
	ErrEnvironmentMissing ErrorCode = "environment_missing"
	ErrEnvironmentInvalid ErrorCode = "environment_invalid"
	ErrDuplicateSubmit    ErrorCode = "duplicate_submit"
	ErrReviewLockConflict ErrorCode = "review_lock_conflict"
	ErrNotFound           ErrorCode = "not_found"
	ErrConditionNotMet    ErrorCode = "condition_not_met"
)

type BusinessError struct {
	Code    ErrorCode
	Message string
}

func (e BusinessError) Error() string {
	return string(e.Code) + ": " + e.Message
}

func NewError(code ErrorCode, message string) error {
	return BusinessError{Code: code, Message: message}
}

func CodeOf(err error) ErrorCode {
	var business BusinessError
	if errors.As(err, &business) {
		return business.Code
	}
	return ""
}
