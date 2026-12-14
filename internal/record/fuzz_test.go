package record

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"testing"
)

func FuzzDecode(f *testing.F) {
	data := validData(f)
	f.Add(data)
	f.Add(bytes.Replace(data, []byte(`"schema": 1`), []byte(`"schema": 2`), 1))
	f.Add(slices.Concat(data, []byte("{}")))
	f.Add(bytes.Replace(data, []byte(`"branch": null`), []byte(`"branch": {"hit": 1, "total": 2}`), 1))

	f.Fuzz(func(t *testing.T, data []byte) {
		rec, err := Decode(bytes.NewReader(data))
		if err != nil {
			if rec != nil {
				t.Fatalf("returned a record alongside error %q", err)
			}
			return
		}
		if err := rec.Validate(); err != nil {
			t.Fatalf("decoded record fails Validate: %v", err)
		}
		var buf bytes.Buffer
		if err := rec.Encode(&buf); err != nil {
			if errors.Is(err, ErrTooLarge) {
				return
			}
			t.Fatalf("Encode: %v", err)
		}
		again, err := Decode(&buf)
		if err != nil {
			t.Fatalf("Decode after Encode: %v", err)
		}
		if !reflect.DeepEqual(rec, again) {
			t.Fatalf("round trip = %+v, want %+v", again, rec)
		}
	})
}
