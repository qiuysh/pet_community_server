package tests

import (
	"testing"

	"pet-community/types"
)

func TestActivityCapabilityGates(t *testing.T) {
	if !types.IsOfflineMeetActivity("offline_meet") {
		t.Fatal("offline_meet should allow offline features")
	}
	if types.IsOfflineMeetActivity("online_vote") {
		t.Fatal("online_vote must not allow offline features")
	}
	if !types.IsSubmissionActivity("online_collect") {
		t.Fatal("online_collect should allow submissions")
	}
	if !types.IsSubmissionActivity("collection") {
		t.Fatal("legacy collection alias should allow submissions")
	}
	if types.IsSubmissionActivity("adopt") {
		t.Fatal("adopt should not be treated as submission activity")
	}
}
