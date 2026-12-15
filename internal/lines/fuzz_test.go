package lines

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"testing"
)

func FuzzDecode(f *testing.F) {
	data := []byte(example)
	f.Add(data)
	f.Add(bytes.Replace(data, []byte(`"schema": 1`), []byte(`"schema": 2`), 1))
	f.Add(slices.Concat(data, []byte("{}")))
	f.Add(bytes.Replace(data, []byte(`[133, 133, 0]`), []byte(`[133, 133]`), 1))
	f.Add(bytes.Replace(data, []byte(`"counts": true`), []byte(`"counts": false`), 1))

	f.Fuzz(func(t *testing.T, data []byte) {
		d, err := Decode(bytes.NewReader(data))
		if err != nil {
			if d != nil {
				t.Fatalf("returned line data alongside error %q", err)
			}
			return
		}
		if err := d.Validate(); err != nil {
			t.Fatalf("decoded line data fails Validate: %v", err)
		}
		var buf bytes.Buffer
		if err := d.Encode(&buf); err != nil {
			if errors.Is(err, ErrTooLarge) {
				return
			}
			t.Fatalf("Encode: %v", err)
		}
		again, err := Decode(&buf)
		if err != nil {
			t.Fatalf("Decode after Encode: %v", err)
		}
		if !reflect.DeepEqual(d, again) {
			t.Fatalf("round trip = %+v, want %+v", again, d)
		}
	})
}
