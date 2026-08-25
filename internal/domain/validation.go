package domain

func ValidateObservation(tray SampleTray, germinated, molded, damaged int) error {
	if tray.Damaged || tray.Excluded {
		return NewError(ErrInvalidState, "sample tray is not eligible for observation")
	}
	if tray.Status == TrayReview {
		return NewError(ErrReviewLockConflict, "sample tray is locked for review")
	}
	if germinated < 0 || molded < 0 || damaged < 0 {
		return NewError(ErrInvalidObservation, "observation counts must not be negative")
	}
	if germinated+molded+damaged > tray.Capacity {
		return NewError(ErrInvalidObservation, "observation counts exceed tray capacity")
	}
	return nil
}

func ValidateEnvironment(rule CropRule, temperature, humidity float64) (bool, string) {
	if temperature < rule.MinTemperature || temperature > rule.MaxTemperature {
		return false, "temperature out of range"
	}
	if humidity < rule.MinHumidity || humidity > rule.MaxHumidity {
		return false, "humidity out of range"
	}
	return true, ""
}
