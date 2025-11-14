package bencode

import (
	"errors"
	"fmt"
)

type Decoder struct {
	data []byte
	pos  int
}

var ErrUnexpectedEOF = errors.New("unexpected end of data")

func Decode(data []byte) (any, error) {
	decoder := &Decoder{data: data}
	v, err := decoder.decodeValue()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (d *Decoder) decodeValue() (any, error) {
	if d.pos >= len(d.data) {
		return nil, ErrUnexpectedEOF
	}

	switch d.data[d.pos] {
	case 'i':
		return d.decodeInt()
	case 'l':
		return d.decodeList()
	case 'd':
		return d.decodeDict()
	default:
		if d.data[d.pos] >= '0' && d.data[d.pos] <= '9' {
			return d.decodeString()
		}
	}

	return nil, errors.New("invalid bencode format")
}

func (d *Decoder) decodeInt() (int64, error) {
	// Format: i<integer>e
	// example: i424560e
	d.pos++ // skip 'i'
	start := d.pos
	for d.pos < len(d.data) && d.data[d.pos] != 'e' {
		d.pos++
	}
	if d.pos >= len(d.data) {
		return 0, ErrUnexpectedEOF
	}

	// validate the integer format
	intStr := string(d.data[start:d.pos])

	// check for negative zero (invalid)
	if intStr == "-0" {
		return 0, errors.New("invalid integer: negative zero not allowed")
	}

	// check for leading zeros (except for "0" itself)
	if len(intStr) > 1 && intStr[0] == '0' {
		return 0, errors.New("invalid integer: leading zeros not allowed")
	}
	if len(intStr) > 2 && intStr[0] == '-' && intStr[1] == '0' {
		return 0, errors.New("invalid integer: leading zeros not allowed")
	}

	var value int64
	_, err := fmt.Sscanf(intStr, "%d", &value)
	if err != nil {
		return 0, err
	}
	d.pos++ // skip 'e'
	return value, nil
}

func (d *Decoder) decodeString() (string, error) {
	start := d.pos
	// read the length
	for d.pos < len(d.data) && d.data[d.pos] != ':' {
		d.pos++
	}

	if d.pos >= len(d.data) {
		return "", ErrUnexpectedEOF
	}

	lenStr := string(d.data[start:d.pos])
	var length int
	_, err := fmt.Sscanf(lenStr, "%d", &length)
	if err != nil {
		return "", err
	}

	d.pos++ // skip ':'

	if d.pos+length > len(d.data) {
		return "", ErrUnexpectedEOF
	}

	s := string(d.data[d.pos : d.pos+length])
	d.pos += length
	return s, nil
}

func (d *Decoder) decodeList() ([]any, error) {
	d.pos++ // skip 'l'
	list := []any{}

	for {
		if d.pos >= len(d.data) {
			return nil, ErrUnexpectedEOF
		}

		if d.data[d.pos] == 'e' {
			d.pos++ // skip 'e'
			return list, nil
		}

		item, err := d.decodeValue()
		if err != nil {
			return nil, err
		}

		list = append(list, item)
	}
}

func (d *Decoder) decodeDict() (map[string]any, error) {
	d.pos++ // skip 'd'
	dict := make(map[string]any)

	for {
		if d.pos >= len(d.data) {
			return nil, ErrUnexpectedEOF
		}

		if d.data[d.pos] == 'e' {
			d.pos++ // skip 'e'
			return dict, nil
		}

		key, err := d.decodeString()
		if err != nil {
			return nil, err
		}

		value, err := d.decodeValue()
		if err != nil {
			return nil, err
		}

		dict[key] = value
	}
}
