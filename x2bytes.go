package x2bytes

import (
	"errors"
	"time"
)

// ToBytesFn is a signature of conversion function.
type ToBytesFn func(dst []byte, val any, args ...any) ([]byte, error)

var (
	// Registry of conversion functions.
	toBytesFnRegistry = make([]ToBytesFn, 0)
	ErrUnknownType    = errors.New("unknown type")
)

// RegisterToBytesFn registers new conversion function.
func RegisterToBytesFn(fn ToBytesFn) {
	for _, f := range toBytesFnRegistry {
		if &f == &fn {
			return
		}
	}
	toBytesFnRegistry = append(toBytesFnRegistry, fn)
}

// ToBytes is a generic conversion function.
//
// Convert val to byte array and append result to the dst.
// Returns dst and conversion error message. Error is nil when succeeded.
func ToBytes(dst []byte, val any, args ...any) ([]byte, error) {
	switch val.(type) {
	case *[]byte, []byte:
		return BytesToBytes(dst, val, args...)
	case *string, string:
		return StrToBytes(dst, val, args...)
	case []rune, *[]rune:
		return RunesToBytes(dst, val, args...)
	case *bool, bool:
		return BoolToBytes(dst, val, args...)
	case int, *int, int8, *int8, int16, *int16, int32, *int32, int64, *int64:
		return IntToBytes(dst, val, args...)
	case uint, *uint, uint8, *uint8, uint16, *uint16, uint32, *uint32, uint64, *uint64:
		return UintToBytes(dst, val, args...)
	case float32, *float32, float64, *float64:
		return FloatToBytes(dst, val, args...)
	case time.Time, *time.Time:
		return TimeToBytes(dst, val, args...)
	case time.Duration, *time.Duration:
		return DurationToBytes(dst, val, args...)
	}

	var err error
	if dst == nil {
		dst = make([]byte, 0)
	}
	for _, fn := range toBytesFnRegistry {
		dst, err = fn(dst, val, args...)
		if err == nil {
			return dst, nil
		}
		if err != ErrUnknownType {
			return dst, err
		}
	}
	return dst, ErrUnknownType
}
