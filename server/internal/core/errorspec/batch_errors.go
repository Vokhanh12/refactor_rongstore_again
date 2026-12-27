package errorspec

import (
	"errors"
	"fmt"
)

// BatchErrors gom các lỗi phát sinh khi chạy nhiều operation.
type BatchErrors struct {
	Items []*OperationFailure
}

func (b *BatchErrors) Add(opID string, err error) {
	if err == nil || b == nil {
		return
	}
	b.Items = append(b.Items, &OperationFailure{
		OpID:  opID,
		Cause: err,
	})
}

func (b *BatchErrors) Empty() bool {
	return len(b.Items) == 0
}

func (b *BatchErrors) Count() int {
	if b == nil {
		return 0
	}
	return len(b.Items)
}

func (b *BatchErrors) HasErrors() bool {
	return b.Count() > 0
}

func (b *BatchErrors) Error() string {
	count := b.Count()
	if count == 0 {
		return "no operation errors"
	}
	return fmt.Sprintf("%d operation errors", count)
}

// AsBatchErrors hỗ trợ kiểm tra lỗi qua errors.As.
func AsBatchErrors(err error) (*BatchErrors, bool) {
	var target *BatchErrors
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}
