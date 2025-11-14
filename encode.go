package bencode

import (
	"bytes"
	"fmt"
	"sort"
)

// Encode encodes the given value into Bencode format.
func Encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	err := encodeValue(&buf, v)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func encodeValue(buf *bytes.Buffer, v any) error {
	switch x := v.(type) {
	// int encoded as "i<value>e"
	case int, int8, int16, int32, int64:
		buf.WriteString("i")
		buf.WriteString(fmt.Sprintf("%d", x))
		buf.WriteString("e")
		return nil
	case string:
		buf.WriteString(fmt.Sprintf("%d:%s", len(x), x))
		return nil
	case []byte:
		buf.WriteString(fmt.Sprintf("%d:", len(x)))
		buf.Write(x)
		return nil
	case []any:
		buf.WriteString("l")
		for _, item := range x {
			if err := encodeValue(buf, item); err != nil {
				return err
			}
		}
		buf.WriteString("e")
		return nil
	case map[string]any:
		buf.WriteString("d")
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys) // required by spec to be sorted

		for _, k := range keys {
			if err := encodeValue(buf, k); err != nil {
				return err
			}
			if err := encodeValue(buf, x[k]); err != nil {
				return err
			}
		}
		buf.WriteString("e")
		return nil
	default:
		return fmt.Errorf("unsupported type: %T", v)
	}
}
