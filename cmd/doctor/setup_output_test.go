// Copyright (c) 2026 Gizzahub
// SPDX-License-Identifier: MIT

package doctor

import (
	"context"
	"encoding/json"
	"testing"
)

func TestDryRunSetupStepDocument(t *testing.T) {
	check := func(context.Context) bool { return true }
	data, err := json.Marshal(SetupStep{Name: "install", Condition: check, PostCheck: check})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil || fields["Name"] != "install" || fields["Condition"] != nil || fields["PostCheck"] != nil {
		t.Fatalf("unexpected step: %s (%v)", data, err)
	}
}
