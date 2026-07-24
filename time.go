package x2bytes

import "time"

func TimeToBytes(dst []byte, val any, args ...any) ([]byte, error) {
	var t *time.Time
	switch x := val.(type) {
	case time.Time:
		t = &x
	case *time.Time:
		t = x
	default:
		return dst, ErrUnknownType
	}
	layout := time.RFC3339
	if len(args) > 0 {
		if s, ok := args[0].(string); ok {
			layout = s
		}
	}
	dst = t.AppendFormat(dst, layout)
	return dst, nil
}

func DurationToBytes(dst []byte, val any, args ...any) ([]byte, error) {
	var d *time.Duration
	switch x := val.(type) {
	case time.Duration:
		d = &x
	case *time.Duration:
		d = x
	default:
		return dst, ErrUnknownType
	}
	dst = append(dst, d.String()...)
	return dst, nil
}
