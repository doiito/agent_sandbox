package main

import "testing"

func TestABIReleaseAnchorDoesNotReplaceInitialAnchor(t *testing.T) {
	root := "../../api/control/v1/"
	initial, released, current := root+"abi-baseline.pb", root+"abi-baseline-v2026.11.17.pb", root+"control.descriptor.pb"
	if err := checkDescriptors(initial, released, current); err != nil {
		t.Fatal(err)
	}
	if err := checkDescriptors(released, released, current); err == nil {
		t.Fatal("published anchor replaced the initial v1 pin")
	}
	if err := checkDescriptors(initial, current, current); err == nil {
		t.Fatal("unpublished descriptor replaced the published pin")
	}
}
