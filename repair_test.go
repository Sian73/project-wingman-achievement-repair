package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixturePath(t *testing.T) string {
	t.Helper()
	path := os.Getenv("PW_TEST_STAT")
	if path == "" {
		t.Skip("PW_TEST_STAT is not set")
	}
	return path
}

func readFixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(fixturePath(t))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func copyFixtureSaveGames(t *testing.T, destination string) map[string]string {
	t.Helper()
	sourceDir := filepath.Dir(fixturePath(t))
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		t.Fatal(err)
	}
	wantHashes := make(map[string]string)
	if err := os.MkdirAll(destination, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(sourceDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(destination, entry.Name()), data, 0o644); err != nil {
			t.Fatal(err)
		}
		wantHashes[entry.Name()] = digest(data)
	}
	if len(wantHashes) == 0 {
		t.Fatal("fixture SaveGames directory is empty")
	}
	return wantHashes
}

func TestPatchFixtureChangesOnlyExpectedFields(t *testing.T) {
	original := readFixture(t)
	inspection, err := inspectSave(original)
	if err != nil {
		t.Fatal(err)
	}
	if inspection.MissionListCount != 24 {
		t.Fatalf("expected 24 mission records, got %d", inspection.MissionListCount)
	}
	if inspection.HasFrontline59 {
		t.Fatal("fixture unexpectedly contains Frontline 59 records")
	}

	patched, err := patchSave(original)
	if err != nil {
		t.Fatal(err)
	}
	if len(patched.Changes) != 12 {
		t.Fatalf("expected 12 changes, got %d", len(patched.Changes))
	}
	if len(original) != len(patched.Data) {
		t.Fatal("fixed-length patch changed the file length")
	}

	wantPairs := make(map[string]bool)
	for _, mission := range repairMissions {
		for _, field := range difficultyFields {
			wantPairs[mission+"."+field] = true
		}
	}
	changedOffsets := make(map[int]bool)
	for _, change := range patched.Changes {
		pair := change.Mission + "." + change.Field
		if !wantPairs[pair] {
			t.Fatalf("unexpected field change: %s", pair)
		}
		delete(wantPairs, pair)
		if change.Before || !change.After {
			t.Fatalf("unexpected boolean transition for %s", pair)
		}
		if original[change.Offset] != 0 || patched.Data[change.Offset] != 1 {
			t.Fatalf("change at %d is not 00 -> 01", change.Offset)
		}
		changedOffsets[change.Offset] = true
	}
	if len(wantPairs) != 0 {
		t.Fatalf("missing expected field changes: %v", wantPairs)
	}
	for i := range original {
		if original[i] != patched.Data[i] && !changedOffsets[i] {
			t.Fatalf("unexpected binary difference at offset %d", i)
		}
	}
	after, err := inspectSave(patched.Data)
	if err != nil {
		t.Fatal(err)
	}
	if !after.AlreadyRepaired || after.PendingFieldCount != 0 {
		t.Fatal("patched save is not in the repaired state")
	}
}

func TestPatchIsIdempotent(t *testing.T) {
	first, err := patchSave(readFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	second, err := patchSave(first.Data)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Changes) != 0 {
		t.Fatalf("second patch made %d changes", len(second.Changes))
	}
	if !bytes.Equal(first.Data, second.Data) || first.AfterHash != second.AfterHash {
		t.Fatal("second patch changed save bytes or hash")
	}
}

func TestRejectsInvalidAndTruncatedFiles(t *testing.T) {
	fixture := readFixture(t)
	for name, data := range map[string][]byte{
		"empty":     nil,
		"not-gvas":  []byte("not a save"),
		"truncated": fixture[:128],
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := inspectSave(data); err == nil {
				t.Fatal("invalid file was accepted")
			}
		})
	}
}

func TestRejectsMissingKnownMission(t *testing.T) {
	data := readFixture(t)
	mutated := append([]byte(nil), data...)
	needle := []byte("scenario_101")
	index := bytes.Index(mutated, needle)
	if index < 0 {
		t.Fatal("fixture does not contain scenario_101")
	}
	mutated[index] = 'x'
	if _, err := inspectSave(mutated); err == nil {
		t.Fatal("save missing a known problematic mission was accepted")
	}
}

func TestRepairFileBacksUpAndVerifiesWholeSaveGames(t *testing.T) {
	temp := t.TempDir()
	saveDir := filepath.Join(temp, "Profile", "SaveGames")
	wantOriginalHashes := copyFixtureSaveGames(t, saveDir)
	localAppData := filepath.Join(temp, "LocalAppData")
	t.Setenv("LOCALAPPDATA", localAppData)
	selected := filepath.Join(saveDir, "stat.sav")

	result, err := repairFile(selected)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed || len(result.Changes) != 12 {
		t.Fatalf("unexpected repair result: changed=%t, changes=%d", result.Changed, len(result.Changes))
	}
	if !strings.HasPrefix(result.BackupRoot, filepath.Join(localAppData, "PW-Achievement-Repair", "Backups")) {
		t.Fatalf("backup outside expected root: %s", result.BackupRoot)
	}
	if _, err := os.Stat(result.ReportPath); err != nil {
		t.Fatalf("repair report missing: %v", err)
	}
	report, err := os.ReadFile(result.ReportPath)
	if err != nil {
		t.Fatal(err)
	}
	if localeCode == "zh-CN" && !bytes.Contains(report, []byte("字段差异")) {
		t.Fatal("Chinese build did not write a Chinese report")
	}
	if localeCode == "en-US" && !bytes.Contains(report, []byte("Field differences")) {
		t.Fatal("English build did not write an English report")
	}

	for name, wantHash := range wantOriginalHashes {
		backupData, err := os.ReadFile(filepath.Join(result.BackupRoot, "SaveGames", name))
		if err != nil {
			t.Fatalf("missing backup for %s: %v", name, err)
		}
		if got := digest(backupData); got != wantHash {
			t.Fatalf("backup hash mismatch for %s: got %s want %s", name, got, wantHash)
		}
		currentData, err := os.ReadFile(filepath.Join(saveDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if name != "stat.sav" && digest(currentData) != wantHash {
			t.Fatalf("non-target save was modified: %s", name)
		}
	}

	beforeSecond, err := os.ReadFile(selected)
	if err != nil {
		t.Fatal(err)
	}
	backupParent := filepath.Dir(result.BackupRoot)
	beforeDirs, err := os.ReadDir(backupParent)
	if err != nil {
		t.Fatal(err)
	}
	second, err := repairFile(selected)
	if err != nil {
		t.Fatal(err)
	}
	if second.Changed || len(second.Changes) != 0 || second.BackupRoot != "" {
		t.Fatalf("idempotent repair unexpectedly wrote data: %+v", second)
	}
	afterSecond, err := os.ReadFile(selected)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(beforeSecond, afterSecond) {
		t.Fatal("idempotent repair changed stat.sav")
	}
	afterDirs, err := os.ReadDir(backupParent)
	if err != nil {
		t.Fatal(err)
	}
	if len(beforeDirs) != len(afterDirs) {
		t.Fatal("idempotent repair created another backup")
	}
}

func TestLocaleKeysUsedByCoreExist(t *testing.T) {
	for _, key := range []string{
		"err.not_gvas", "err.backup_stat_verify", "report.title", "report.rollback",
		"gui.app_title", "gui.choose", "gui.repair", "gui.repair_done_body",
	} {
		if got := tr(key); got == key {
			t.Fatalf("missing locale key %q", key)
		}
	}
}
