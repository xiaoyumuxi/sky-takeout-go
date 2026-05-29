package web

import (
	"encoding/json"
	"testing"
)

func TestFlexInt64FromNumberAndString(t *testing.T) {
	var v struct {
		A FlexInt64 `json:"a"`
		B FlexInt64 `json:"b"`
		C FlexInt64 `json:"c"`
	}
	if err := json.Unmarshal([]byte(`{"a": 12, "b": "34", "c": ""}`), &v); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if v.A.Int64() != 12 {
		t.Errorf("expected 12, got %d", v.A.Int64())
	}
	if v.B.Int64() != 34 {
		t.Errorf("expected 34, got %d", v.B.Int64())
	}
	if v.C.Int64() != 0 {
		t.Errorf("expected 0 for empty, got %d", v.C.Int64())
	}
}

func TestFlexIntAndFloat(t *testing.T) {
	var v struct {
		N FlexInt   `json:"n"`
		P FlexFloat `json:"p"`
		Q FlexFloat `json:"q"`
	}
	if err := json.Unmarshal([]byte(`{"n": "5", "p": 9.9, "q": "12.50"}`), &v); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if v.N.Int() != 5 {
		t.Errorf("expected 5, got %d", v.N.Int())
	}
	if v.P.Float64() != 9.9 {
		t.Errorf("expected 9.9, got %v", v.P.Float64())
	}
	if v.Q.Float64() != 12.5 {
		t.Errorf("expected 12.5, got %v", v.Q.Float64())
	}
}

func TestFlexInt64FromFloatString(t *testing.T) {
	var v struct {
		A FlexInt64 `json:"a"`
	}
	if err := json.Unmarshal([]byte(`{"a": "12.0"}`), &v); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if v.A.Int64() != 12 {
		t.Errorf("expected 12, got %d", v.A.Int64())
	}
}
