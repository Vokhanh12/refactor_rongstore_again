package errorspec

import (
	"fmt"
)

// OperationFailure đại diện cho lỗi xảy ra ở một operation cụ thể.
type OperationFailure struct {
	OpID  string
	Cause error
}

func (f *OperationFailure) Error() string {
	if f == nil || f.Cause == nil {
		return ""
	}
	if f.OpID == "" {
		return f.Cause.Error()
	}
	return fmt.Sprintf("op %s: %v", f.OpID, f.Cause)
}

func (f *OperationFailure) Unwrap() error {
	if f == nil {
		return nil
	}
	return f.Cause
}
