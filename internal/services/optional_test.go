package services

import (
	"encoding/json"
	"testing"
)

func TestOptionalUnmarshal(t *testing.T) {
	var v struct {
		Absent  Optional[string] `json:"absent"`
		Null    Optional[string] `json:"null"`
		Present Optional[string] `json:"present"`
	}

	if err := json.Unmarshal([]byte(`{"null": null, "present": "x"}`), &v); err != nil {
		t.Fatal(err)
	}

	if v.Absent.Set {
		t.Errorf("absent: got %+v", v.Absent)
	}
	if !v.Null.Set || !v.Null.Null {
		t.Errorf("null: got %+v", v.Null)
	}
	if !v.Present.Set || v.Present.Null || v.Present.Value != "x" {
		t.Errorf("present: got %+v", v.Present)
	}
}
