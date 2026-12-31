// Copyright (c) Facebook, Inc. and its affiliates. All Rights Reserved.

package witai

import (
	"strings"
	"testing"
)

func TestDecodeDictation(t *testing.T) {
	stream := `{"text": "Hi this"}
{"text": "Hi this is a test file"}`

	tests := []struct {
		name     string
		input    string
		wantText string
	}{
		{"two objects", stream, "Hi this is a test file"},
		{"trailing whitespace", stream + "\n\n  \n", "Hi this is a test file"},
		{"single object", `{"text": "hello"}`, "hello"},
	}
	for _, tt := range tests {
		resp, err := decodeDictation(strings.NewReader(tt.input))
		if err != nil {
			t.Fatalf("%s: unexpected err: %v", tt.name, err)
		}
		if resp == nil || resp.Text != tt.wantText {
			t.Fatalf("%s: expected text %q, got %+v", tt.name, tt.wantText, resp)
		}
	}
}

func TestDecodeDictationEmpty(t *testing.T) {
	resp, err := decodeDictation(strings.NewReader(""))
	if err != nil || resp != nil {
		t.Fatalf("expected nil response and nil err, got %+v, %v", resp, err)
	}
}

func TestDecodeDictationInvalid(t *testing.T) {
	inputs := map[string]string{
		"truncated second object": `{"text": "Hi this"}` + "\n" + `{"text": "Hi th`,
		"invalid first object":    `not json`,
	}
	for name, input := range inputs {
		if _, err := decodeDictation(strings.NewReader(input)); err == nil {
			t.Fatalf("%s: expected an error, got nil", name)
		}
	}
}
