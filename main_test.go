package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunWithArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--rate", "1", "--burst", "2", "alpha", "alpha", "alpha"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "summary allowed=2 rejected=1 keys=1") {
		t.Fatalf("unexpected summary: %s", stdout.String())
	}
}

func TestRunJSONFromStdin(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--rate", "1", "--burst", "1", "--json"}, strings.NewReader("alpha\nalpha\n"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, stderr.String())
	}
	var snap Snapshot
	if err := json.Unmarshal(stdout.Bytes(), &snap); err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}
	if snap.Allowed != 1 || snap.Rejected != 1 {
		t.Fatalf("totals = %d/%d, want 1/1", snap.Allowed, snap.Rejected)
	}
	if len(snap.Keys) != 1 || snap.Keys[0].Key != "alpha" {
		t.Fatalf("unexpected keys: %+v", snap.Keys)
	}
}

func TestRunRejectsMissingKeys(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--rate", "1", "--burst", "1"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "provide keys") {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}
}

func TestRunRejectsInvalidRate(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--rate", "0"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "rate must be positive") {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}
}
