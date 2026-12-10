package featuregate

import (
	"reflect"
	"testing"
)

func TestFeatureGateStateRoundTrip(t *testing.T) {
	source := UserDefinedFeatureGate()
	if err := source.SetFeatureState(ExampleFeature1, false); err != nil {
		t.Fatal(err)
	}
	if err := source.SetFeatureState(ExampleFeature2, true); err != nil {
		t.Fatal(err)
	}

	want := map[string]bool{string(ExampleFeature1): false, string(ExampleFeature2): true, string(ExampleFeature3): false}
	snapshot := source.KnownFeatures()
	if !reflect.DeepEqual(snapshot, want) {
		t.Fatalf("snapshot = %v, want %v", snapshot, want)
	}
	target := UserDefinedFeatureGate()
	if err := target.SetFromMap(snapshot); err != nil {
		t.Fatal(err)
	}
	for name, expected := range want {
		if got := target.Enabled(Feature(name)); got != expected {
			t.Errorf("Enabled(%q) = %t, want %t", name, got, expected)
		}
	}
	if err := target.SetFromMap(map[string]bool{"unregistered": true}); err == nil {
		t.Error("setting an unregistered feature should fail")
	}
}
