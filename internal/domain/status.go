package domain

type BatchStatus string

const (
	BatchFiled      BatchStatus = "已建档"
	BatchAllocated  BatchStatus = "已分配"
	BatchObserving  BatchStatus = "观察中"
	BatchReviewing  BatchStatus = "复核中"
	BatchConclusion BatchStatus = "待结论"
	BatchClosed     BatchStatus = "已结论"
	BatchTerminated BatchStatus = "已终止"
)

func CanTransition(from, to BatchStatus) bool {
	if from == BatchTerminated || from == BatchClosed {
		return false
	}
	switch from {
	case BatchFiled:
		return to == BatchAllocated || to == BatchTerminated
	case BatchAllocated:
		return to == BatchObserving || to == BatchTerminated
	case BatchObserving:
		return to == BatchReviewing || to == BatchConclusion || to == BatchTerminated
	case BatchReviewing:
		return to == BatchObserving || to == BatchConclusion || to == BatchTerminated
	case BatchConclusion:
		return to == BatchClosed || to == BatchTerminated
	default:
		return false
	}
}

func EnsureTransition(from, to BatchStatus) error {
	if !CanTransition(from, to) {
		return NewError(ErrInvalidState, "batch state transition is not allowed")
	}
	return nil
}
