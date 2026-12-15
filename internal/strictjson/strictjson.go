package strictjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

type Decoder struct {
	Prefix   string
	MaxBytes int
	TooLarge error
}

var fieldPattern = regexp.MustCompile(`^[a-z0-9_]+(\.[a-z0-9_]+)*$`)

func (d Decoder) Decode(r io.Reader, v any) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, int64(d.MaxBytes)+1))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", d.Prefix, err)
	}
	if len(data) > d.MaxBytes {
		if d.TooLarge == nil {
			return nil, d.errorf(fmt.Sprintf("larger than %d bytes", d.MaxBytes))
		}
		return nil, d.TooLarge
	}
	if !utf8.Valid(data) {
		return nil, d.errorf("not valid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return nil, d.Error(err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, d.errorf("trailing data after the object")
	}
	return data, nil
}

func (d Decoder) Error(err error) error {
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.As(err, &typeErr):
		field := "a value"
		if len(typeErr.Field) <= 100 && fieldPattern.MatchString(strings.ToLower(typeErr.Field)) {
			field = strings.ToLower(typeErr.Field)
		}
		return d.errorf(field + " has the wrong type")
	case strings.HasPrefix(err.Error(), "json: unknown field"):
		return d.errorf("unknown field")
	}
	return d.errorf("not valid JSON")
}

func (d Decoder) errorf(msg string) error {
	return errors.New(d.Prefix + ": " + msg)
}
