package flags

import "testing"

func TestEvaluateSimpleFlag(t *testing.T) {
	flag := Flag{Key: "checkout-v2", Enabled: true}
	enabled, variant := Evaluate(flag, "user-42")
	if !enabled || variant != "control" {
		t.Fatalf("expected enabled control, got %v %q", enabled, variant)
	}
}

func TestEvaluateDisabled(t *testing.T) {
	flag := Flag{Key: "beta", Enabled: false}
	enabled, _ := Evaluate(flag, "user-1")
	if enabled {
		t.Fatal("disabled flag should evaluate false")
	}
}

func TestEvaluateABConsistent(t *testing.T) {
	flag := Flag{
		Key:     "hero-copy",
		Enabled: true,
		Variants: []Variant{
			{Key: "a", Weight: 0.5},
			{Key: "b", Weight: 0.5},
		},
	}
	_, v1 := Evaluate(flag, "stable-user")
	_, v2 := Evaluate(flag, "stable-user")
	if v1 != v2 {
		t.Fatalf("same user should get same variant: %q vs %q", v1, v2)
	}
}

func TestValidateWeights(t *testing.T) {
	err := Validate(Flag{
		Key: "bad",
		Variants: []Variant{
			{Key: "a", Weight: 0.8},
			{Key: "b", Weight: 0.5},
		},
	})
	if err == nil {
		t.Fatal("expected validation error for overweight variants")
	}
}
