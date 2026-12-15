package strictjson

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

var errTooLarge = errors.New("too large")

var dec = Decoder{Prefix: "thing", MaxBytes: 64, TooLarge: errTooLarge}

type target struct {
	Name  string `json:"name"`
	Items []struct {
		N int `json:"n"`
	} `json:"items"`
}

func TestDecodeAccepts(t *testing.T) {
	input := `{"name": "a", "items": [{"n": 1}]}`
	input += strings.Repeat(" ", dec.MaxBytes-len(input))
	var v target
	data, err := dec.Decode(strings.NewReader(input), &v)
	if err != nil {
		t.Fatalf("Decode of %d bytes: %v", dec.MaxBytes, err)
	}
	if string(data) != input {
		t.Errorf("Decode returned %q, want the input", data)
	}
	if v.Name != "a" || len(v.Items) != 1 || v.Items[0].N != 1 {
		t.Errorf("decoded %+v", v)
	}
}

func TestDecodeRejects(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"over MaxBytes", `{"name": "a"}` + strings.Repeat(" ", 52), "too large"},
		{"invalid UTF-8", "{\"name\": \"\xff\"}", "thing: not valid UTF-8"},
		{"unknown field", `{"other": 1}`, "thing: unknown field"},
		{"trailing object", `{"name": "a"}{}`, "thing: trailing data after the object"},
		{"trailing garbage", `{"name": "a"} x`, "thing: trailing data after the object"},
		{"nested wrong type", `{"items": [{"n": "1"}]}`, "thing: items.0.n has the wrong type"},
		{"key in another case with the wrong type", `{"NAME": 1}`, "thing: name has the wrong type"},
		{"wrong top-level type", `[]`, "thing: a value has the wrong type"},
		{"truncated", `{"name": `, "thing: not valid JSON"},
		{"empty", "", "thing: not valid JSON"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v target
			data, err := dec.Decode(strings.NewReader(tt.input), &v)
			if err == nil || err.Error() != tt.want {
				t.Fatalf("Decode = %v, want %q", err, tt.want)
			}
			if data != nil {
				t.Errorf("Decode returned data alongside %q", err)
			}
		})
	}
}

func TestDecodeTooLargeIsTheGivenError(t *testing.T) {
	_, err := dec.Decode(bytes.NewReader(bytes.Repeat([]byte(" "), dec.MaxBytes+1)), &target{})
	if !errors.Is(err, errTooLarge) {
		t.Fatalf("Decode = %v, want errTooLarge", err)
	}
}

func TestDecodeTooLargeWithoutTheGivenError(t *testing.T) {
	bare := Decoder{Prefix: "thing", MaxBytes: 4}
	v := target{Name: "untouched"}
	data, err := bare.Decode(strings.NewReader(`{"name": "x"}`), &v)
	if err == nil || err.Error() != "thing: larger than 4 bytes" {
		t.Fatalf("Decode = %v, want %q", err, "thing: larger than 4 bytes")
	}
	if data != nil || v.Name != "untouched" {
		t.Errorf("Decode returned %q and set %+v alongside the error", data, v)
	}
}

func TestDecodeReadError(t *testing.T) {
	_, err := dec.Decode(iotest.ErrReader(iotest.ErrTimeout), &target{})
	if !errors.Is(err, iotest.ErrTimeout) || !strings.HasPrefix(err.Error(), "thing: ") {
		t.Fatalf("Decode = %v, want the read error under the prefix", err)
	}
}

func TestErrorOmitsInput(t *testing.T) {
	hostile := "@octocat [x](https://example.invalid)" + strings.Repeat("a", 1000)
	long := Decoder{Prefix: "thing", MaxBytes: 1 << 20, TooLarge: errTooLarge}
	tests := []struct {
		name  string
		input string
	}{
		{"long unknown key", `{"` + hostile + `": 1}`},
		{"long number", `{"items": [{"n": ` + strings.Repeat("9", 5000) + `}]}`},
		{"long string in a number", `{"items": [{"n": "` + hostile + `"}]}`},
		{"long garbage", hostile},
		{"folded key with the wrong type", `{"\u017fame": 1}`},
		{"long key in another case", `{"NAME": "a", "` + strings.ToUpper(hostile) + `": 1}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := long.Decode(strings.NewReader(tt.input), &target{})
			if err == nil {
				t.Fatal("Decode accepted the input")
			}
			msg := err.Error()
			if len(msg) > 200 || strings.Contains(msg, "octocat") || strings.Contains(strings.ToLower(msg), "aaaa") || strings.Contains(msg, "9999") || strings.Contains(msg, "\u017f") {
				t.Errorf("error carries input text (%d bytes): %.300s", len(msg), msg)
			}
		})
	}
}
