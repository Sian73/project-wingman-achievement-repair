package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf16"
)

const (
	appVersion        = "0.1.0"
	missionIDProperty = "missionID_2_9465D063458EFC84D5E1AE9EA796E33A"
)

var difficultyFields = []string{"easy", "normal", "hard", "mercenary"}
var repairMissions = []string{"showfloor01", "showfloor02", "scenario_101"}

var baseCampaignMissions = []string{
	"campaign_01", "campaign_02", "campaign_03", "campaign_04", "campaign_05",
	"campaign_06", "campaign_07", "campaign_08", "campaign_09", "Campaign_10",
	"Campaign_11", "Campaign_13", "Campaign_14", "Campaign_15", "Campaign_16",
	"campaign_16.2", "Campaign_17", "Campaign_18", "Campaign_19", "Campaign_20",
	"Campaign_22",
}

type fieldState struct {
	Value  bool
	Offset int
}

type missionRecord struct {
	Name   string
	Fields map[string]fieldState
	Start  int
	End    int
}

type saveInspection struct {
	FileSize          int
	SHA256            string
	MissionListCount  int
	MissionListSize   int
	MissionListStart  int
	MissionListEnd    int
	Missions          []missionRecord
	MissionByName     map[string]missionRecord
	HasFrontline59    bool
	AlreadyRepaired   bool
	PendingFieldCount int
}

type fieldChange struct {
	Mission string
	Field   string
	Offset  int
	Before  bool
	After   bool
}

type patchResult struct {
	Data       []byte
	BeforeHash string
	AfterHash  string
	Changes    []fieldChange
}

type backupResult struct {
	Root       string
	BackupPath string
	Files      []backupFile
}

type backupFile struct {
	RelativePath string
	Size         int64
	SHA256       string
}

type repairResult struct {
	Changed    bool
	Changes    []fieldChange
	BeforeHash string
	AfterHash  string
	BackupRoot string
	ReportPath string
}

type cursor struct {
	data []byte
}

type fstringValue struct {
	Value string
	Start int
	End   int
}

type propertyTag struct {
	Name           string
	Type           string
	Size           int
	ArrayIndex     int
	Start          int
	MetadataOffset int
	Terminal       bool
	End            int
}

func (c cursor) i32(offset int) (int, error) {
	if offset < 0 || offset+4 > len(c.data) {
		return 0, errors.New(tr("err.i32_bounds", offset))
	}
	return int(int32(binary.LittleEndian.Uint32(c.data[offset : offset+4]))), nil
}

func (c cursor) fstring(offset int) (fstringValue, error) {
	length, err := c.i32(offset)
	if err != nil {
		return fstringValue{}, err
	}
	if length == 0 {
		return fstringValue{Start: offset, End: offset + 4}, nil
	}
	if length > 0 {
		end := offset + 4 + length
		if end > len(c.data) || c.data[end-1] != 0 {
			return fstringValue{}, errors.New(tr("err.ansi_fstring", offset))
		}
		return fstringValue{
			Value: string(c.data[offset+4 : end-1]),
			Start: offset,
			End:   end,
		}, nil
	}

	chars := -length
	end := offset + 4 + chars*2
	if end > len(c.data) || binary.LittleEndian.Uint16(c.data[end-2:end]) != 0 {
		return fstringValue{}, errors.New(tr("err.utf16_fstring", offset))
	}
	units := make([]uint16, 0, chars-1)
	for pos := offset + 4; pos < end-2; pos += 2 {
		units = append(units, binary.LittleEndian.Uint16(c.data[pos:pos+2]))
	}
	return fstringValue{
		Value: string(utf16.Decode(units)),
		Start: offset,
		End:   end,
	}, nil
}

func (c cursor) tag(offset int) (propertyTag, error) {
	name, err := c.fstring(offset)
	if err != nil {
		return propertyTag{}, err
	}
	if name.Value == "None" {
		return propertyTag{Name: "None", Start: offset, End: name.End, Terminal: true}, nil
	}
	typeName, err := c.fstring(name.End)
	if err != nil {
		return propertyTag{}, err
	}
	size, err := c.i32(typeName.End)
	if err != nil {
		return propertyTag{}, err
	}
	arrayIndex, err := c.i32(typeName.End + 4)
	if err != nil {
		return propertyTag{}, err
	}
	if size < 0 {
		return propertyTag{}, errors.New(tr("err.negative_property_size", name.Value))
	}
	return propertyTag{
		Name:           name.Value,
		Type:           typeName.Value,
		Size:           size,
		ArrayIndex:     arrayIndex,
		Start:          offset,
		MetadataOffset: typeName.End + 8,
	}, nil
}

func findAll(data, needle []byte) []int {
	var hits []int
	for offset := 0; offset <= len(data)-len(needle); {
		rel := bytes.Index(data[offset:], needle)
		if rel < 0 {
			break
		}
		hit := offset + rel
		hits = append(hits, hit)
		offset = hit + 1
	}
	return hits
}

func parseBoolTag(c cursor, offset int, expected string) (fieldState, int, error) {
	tag, err := c.tag(offset)
	if err != nil {
		return fieldState{}, 0, err
	}
	if tag.Terminal || !strings.HasPrefix(tag.Name, expected+"_") {
		return fieldState{}, 0, errors.New(tr("err.missing_bool", offset, expected))
	}
	if tag.Type != "BoolProperty" || tag.Size != 0 || tag.ArrayIndex != 0 {
		return fieldState{}, 0, errors.New(tr("err.unsupported_property", tag.Name))
	}
	if tag.MetadataOffset+2 > len(c.data) {
		return fieldState{}, 0, errors.New(tr("err.bool_bounds", tag.Name))
	}
	value := c.data[tag.MetadataOffset]
	guidFlag := c.data[tag.MetadataOffset+1]
	if value != 0 && value != 1 {
		return fieldState{}, 0, errors.New(tr("err.invalid_bool", tag.Name))
	}
	if guidFlag != 0 {
		return fieldState{}, 0, errors.New(tr("err.property_guid", tag.Name))
	}
	return fieldState{Value: value == 1, Offset: tag.MetadataOffset}, tag.MetadataOffset + 2, nil
}

func parseMissionRecord(c cursor, offset int) (missionRecord, error) {
	tag, err := c.tag(offset)
	if err != nil {
		return missionRecord{}, err
	}
	if tag.Terminal || !strings.HasPrefix(tag.Name, "missionID_") || tag.Type != "NameProperty" || tag.ArrayIndex != 0 {
		return missionRecord{}, errors.New(tr("err.unsupported_mission_record", offset))
	}
	if tag.MetadataOffset >= len(c.data) || c.data[tag.MetadataOffset] != 0 {
		return missionRecord{}, errors.New(tr("err.mission_guid"))
	}
	missionName, err := c.fstring(tag.MetadataOffset + 1)
	if err != nil {
		return missionRecord{}, err
	}
	if missionName.End-(tag.MetadataOffset+1) != tag.Size {
		return missionRecord{}, errors.New(tr("err.mission_length", missionName.Value))
	}

	record := missionRecord{
		Name:   missionName.Value,
		Fields: make(map[string]fieldState),
		Start:  offset,
	}
	next := missionName.End
	for _, field := range difficultyFields {
		state, end, err := parseBoolTag(c, next, field)
		if err != nil {
			return missionRecord{}, errors.New(tr("err.mission_nested", missionName.Value, err))
		}
		record.Fields[field] = state
		next = end
	}
	terminal, err := c.fstring(next)
	if err != nil {
		return missionRecord{}, err
	}
	if terminal.Value != "None" {
		return missionRecord{}, errors.New(tr("err.mission_terminator", missionName.Value))
	}
	record.End = terminal.End
	return record, nil
}

func inspectSave(data []byte) (saveInspection, error) {
	if len(data) < 4 || string(data[:4]) != "GVAS" {
		return saveInspection{}, errors.New(tr("err.not_gvas"))
	}
	if !bytes.Contains(data, []byte("++UE4+Release-4.27\x00")) {
		return saveInspection{}, errors.New(tr("err.unsupported_ue"))
	}
	if !bytes.Contains(data, []byte("StatsAndSaveGame.StatsAndSaveGame_C\x00")) {
		return saveInspection{}, errors.New(tr("err.not_stat"))
	}

	c := cursor{data: data}
	listHits := findAll(data, []byte("MissionList\x00"))
	if len(listHits) != 1 || listHits[0] < 4 {
		return saveInspection{}, errors.New(tr("err.mission_list_hits", len(listHits)))
	}
	listTag, err := c.tag(listHits[0] - 4)
	if err != nil {
		return saveInspection{}, err
	}
	if listTag.Name != "MissionList" || listTag.Type != "ArrayProperty" || listTag.ArrayIndex != 0 {
		return saveInspection{}, errors.New(tr("err.mission_list_tag"))
	}
	inner, err := c.fstring(listTag.MetadataOffset)
	if err != nil {
		return saveInspection{}, err
	}
	if inner.Value != "StructProperty" || inner.End >= len(data) || data[inner.End] != 0 {
		return saveInspection{}, errors.New(tr("err.mission_list_inner"))
	}
	valueOffset := inner.End + 1
	count, err := c.i32(valueOffset)
	if err != nil {
		return saveInspection{}, err
	}
	valueEnd := valueOffset + listTag.Size
	if count <= 0 || valueEnd > len(data) {
		return saveInspection{}, errors.New(tr("err.mission_list_bounds"))
	}

	missionNeedle := []byte(missionIDProperty + "\x00")
	relHits := findAll(data[valueOffset:valueEnd], missionNeedle)
	if len(relHits) != count {
		return saveInspection{}, errors.New(tr("err.mission_list_count", count, len(relHits)))
	}

	inspection := saveInspection{
		FileSize:         len(data),
		MissionListCount: count,
		MissionListSize:  listTag.Size,
		MissionListStart: valueOffset,
		MissionListEnd:   valueEnd,
		MissionByName:    make(map[string]missionRecord),
	}
	for _, relHit := range relHits {
		record, err := parseMissionRecord(c, valueOffset+relHit-4)
		if err != nil {
			return saveInspection{}, err
		}
		if _, exists := inspection.MissionByName[record.Name]; exists {
			return saveInspection{}, errors.New(tr("err.duplicate_mission", record.Name))
		}
		inspection.Missions = append(inspection.Missions, record)
		inspection.MissionByName[record.Name] = record
		if strings.HasPrefix(record.Name, "MF_0") {
			inspection.HasFrontline59 = true
		}
	}
	for i := 1; i < len(inspection.Missions); i++ {
		if inspection.Missions[i-1].End != inspection.Missions[i].Start {
			return saveInspection{}, errors.New(tr("err.unknown_mission_data", inspection.Missions[i-1].Name, inspection.Missions[i].Name))
		}
	}
	for _, name := range baseCampaignMissions {
		if _, ok := inspection.MissionByName[name]; !ok {
			return saveInspection{}, errors.New(tr("err.missing_base_mission", name))
		}
	}
	for _, name := range repairMissions {
		record, ok := inspection.MissionByName[name]
		if !ok {
			return saveInspection{}, errors.New(tr("err.missing_repair_mission", name))
		}
		for _, field := range difficultyFields {
			if !record.Fields[field].Value {
				inspection.PendingFieldCount++
			}
		}
	}
	inspection.AlreadyRepaired = inspection.PendingFieldCount == 0
	hash := sha256.Sum256(data)
	inspection.SHA256 = hex.EncodeToString(hash[:])
	return inspection, nil
}

func patchSave(data []byte) (patchResult, error) {
	inspection, err := inspectSave(data)
	if err != nil {
		return patchResult{}, err
	}
	result := patchResult{Data: append([]byte(nil), data...), BeforeHash: inspection.SHA256}
	for _, missionName := range repairMissions {
		record := inspection.MissionByName[missionName]
		for _, field := range difficultyFields {
			state := record.Fields[field]
			if state.Value {
				continue
			}
			result.Data[state.Offset] = 1
			result.Changes = append(result.Changes, fieldChange{
				Mission: missionName,
				Field:   field,
				Offset:  state.Offset,
				Before:  false,
				After:   true,
			})
		}
	}
	afterInspection, err := inspectSave(result.Data)
	if err != nil {
		return patchResult{}, errors.New(tr("err.reparse_after_patch", err))
	}
	if !afterInspection.AlreadyRepaired {
		return patchResult{}, errors.New(tr("err.patch_not_repaired"))
	}

	expectedOffsets := make(map[int]struct{}, len(result.Changes))
	for _, change := range result.Changes {
		expectedOffsets[change.Offset] = struct{}{}
	}
	diffCount := 0
	for i := range data {
		if data[i] == result.Data[i] {
			continue
		}
		diffCount++
		if _, ok := expectedOffsets[i]; !ok || data[i] != 0 || result.Data[i] != 1 {
			return patchResult{}, errors.New(tr("err.unexpected_diff", i))
		}
	}
	if diffCount != len(result.Changes) {
		return patchResult{}, errors.New(tr("err.diff_count"))
	}
	afterHash := sha256.Sum256(result.Data)
	result.AfterHash = hex.EncodeToString(afterHash[:])
	return result, nil
}

func inspectFile(path string) (saveInspection, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return saveInspection{}, errors.New(tr("err.read_file", err))
	}
	return inspectSave(data)
}

func fileSHA256(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), size, nil
}

func copyAndVerifyFile(source, destination string) (backupFile, error) {
	info, err := os.Stat(source)
	if err != nil {
		return backupFile{}, err
	}
	if !info.Mode().IsRegular() {
		return backupFile{}, errors.New(tr("err.non_regular_backup", source))
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return backupFile{}, err
	}
	in, err := os.Open(source)
	if err != nil {
		return backupFile{}, err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return backupFile{}, err
	}
	copyErr := error(nil)
	if _, err := io.Copy(out, in); err != nil {
		copyErr = err
	}
	if err := out.Sync(); copyErr == nil && err != nil {
		copyErr = err
	}
	if err := out.Close(); copyErr == nil && err != nil {
		copyErr = err
	}
	if copyErr != nil {
		return backupFile{}, copyErr
	}
	_ = os.Chtimes(destination, info.ModTime(), info.ModTime())
	sourceHash, sourceSize, err := fileSHA256(source)
	if err != nil {
		return backupFile{}, err
	}
	destinationHash, destinationSize, err := fileSHA256(destination)
	if err != nil {
		return backupFile{}, err
	}
	if sourceHash != destinationHash || sourceSize != destinationSize {
		return backupFile{}, errors.New(tr("err.backup_verify", source))
	}
	return backupFile{Size: sourceSize, SHA256: sourceHash}, nil
}

func createBackup(selectedPath string) (backupResult, error) {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return backupResult{}, errors.New(tr("err.no_localappdata"))
	}
	stamp := time.Now().Format("20060102-150405.000")
	root := filepath.Join(localAppData, "PW-Achievement-Repair", "Backups", stamp)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return backupResult{}, errors.New(tr("err.create_backup_dir", err))
	}

	result := backupResult{Root: root}
	selectedDir := filepath.Dir(selectedPath)
	if strings.EqualFold(filepath.Base(selectedDir), "SaveGames") {
		backupDir := filepath.Join(root, "SaveGames")
		entries, err := os.ReadDir(selectedDir)
		if err != nil {
			return backupResult{}, errors.New(tr("err.read_savegames", err))
		}
		for _, entry := range entries {
			if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
				return backupResult{}, errors.New(tr("err.unsupported_savegames_entry", entry.Name()))
			}
			source := filepath.Join(selectedDir, entry.Name())
			destination := filepath.Join(backupDir, entry.Name())
			file, err := copyAndVerifyFile(source, destination)
			if err != nil {
				return backupResult{}, err
			}
			file.RelativePath = filepath.Join("SaveGames", entry.Name())
			result.Files = append(result.Files, file)
		}
		result.BackupPath = filepath.Join(backupDir, filepath.Base(selectedPath))
	} else {
		destination := filepath.Join(root, "SelectedFile", filepath.Base(selectedPath))
		file, err := copyAndVerifyFile(selectedPath, destination)
		if err != nil {
			return backupResult{}, err
		}
		file.RelativePath = filepath.Join("SelectedFile", filepath.Base(selectedPath))
		result.Files = append(result.Files, file)
		result.BackupPath = destination
	}
	sort.Slice(result.Files, func(i, j int) bool { return result.Files[i].RelativePath < result.Files[j].RelativePath })
	return result, nil
}

func writeReport(result repairResult, selectedPath string, inspection saveInspection, backup backupResult) (string, error) {
	var b strings.Builder
	fmt.Fprint(&b, tr("report.title", appVersion))
	fmt.Fprint(&b, tr("report.generated", time.Now().Format("2006-01-02 15:04:05 -0700")))
	fmt.Fprint(&b, tr("report.selected", selectedPath))
	fmt.Fprint(&b, tr("report.size", inspection.FileSize))
	fmt.Fprint(&b, tr("report.mission_list", inspection.MissionListCount, inspection.MissionListSize))
	fmt.Fprint(&b, tr("report.frontline", inspection.HasFrontline59))
	fmt.Fprint(&b, tr("report.before_hash", result.BeforeHash))
	fmt.Fprint(&b, tr("report.after_hash", result.AfterHash))
	fmt.Fprint(&b, tr("report.backup_file", backup.BackupPath))
	fmt.Fprint(&b, tr("report.differences"))
	for _, change := range result.Changes {
		fmt.Fprint(&b, tr("report.change", change.Mission, change.Field, change.Offset))
	}
	if len(result.Changes) == 0 {
		fmt.Fprint(&b, tr("report.no_changes"))
	}
	fmt.Fprint(&b, tr("report.manifest"))
	for _, file := range backup.Files {
		fmt.Fprint(&b, tr("report.manifest_item", file.RelativePath, file.Size, file.SHA256))
	}
	fmt.Fprint(&b, tr("report.rollback"))
	reportPath := filepath.Join(backup.Root, "repair-report.txt")
	if err := os.WriteFile(reportPath, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return reportPath, nil
}

func repairFile(path string) (repairResult, error) {
	original, err := os.ReadFile(path)
	if err != nil {
		return repairResult{}, errors.New(tr("err.read_selected", err))
	}
	inspection, err := inspectSave(original)
	if err != nil {
		return repairResult{}, err
	}
	patch, err := patchSave(original)
	if err != nil {
		return repairResult{}, err
	}
	if len(patch.Changes) == 0 {
		return repairResult{Changed: false, BeforeHash: patch.BeforeHash, AfterHash: patch.AfterHash}, nil
	}

	backup, err := createBackup(path)
	if err != nil {
		return repairResult{}, err
	}
	backupHash, _, err := fileSHA256(backup.BackupPath)
	if err != nil || backupHash != patch.BeforeHash {
		return repairResult{}, errors.New(tr("err.backup_stat_verify"))
	}
	current, err := os.ReadFile(path)
	if err != nil {
		return repairResult{}, err
	}
	currentHash := sha256.Sum256(current)
	if hex.EncodeToString(currentHash[:]) != patch.BeforeHash {
		return repairResult{}, errors.New(tr("err.changed_during_backup"))
	}

	temp, err := os.CreateTemp(filepath.Dir(path), ".pwar-*.tmp")
	if err != nil {
		return repairResult{}, errors.New(tr("err.create_temp", err))
	}
	tempPath := temp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tempPath)
		}
	}()
	if _, err := temp.Write(patch.Data); err != nil {
		temp.Close()
		return repairResult{}, err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return repairResult{}, err
	}
	if err := temp.Close(); err != nil {
		return repairResult{}, err
	}
	if _, err := inspectFile(tempPath); err != nil {
		return repairResult{}, errors.New(tr("err.temp_verify", err))
	}
	if err := replaceFileAtomic(tempPath, path); err != nil {
		return repairResult{}, errors.New(tr("err.replace_save", err))
	}
	cleanup = false
	written, err := os.ReadFile(path)
	if err != nil {
		return repairResult{}, err
	}
	writtenHash := sha256.Sum256(written)
	if hex.EncodeToString(writtenHash[:]) != patch.AfterHash {
		return repairResult{}, errors.New(tr("err.written_hash"))
	}
	if _, err := inspectSave(written); err != nil {
		return repairResult{}, errors.New(tr("err.reparse_written", err))
	}

	result := repairResult{
		Changed:    true,
		Changes:    patch.Changes,
		BeforeHash: patch.BeforeHash,
		AfterHash:  patch.AfterHash,
		BackupRoot: backup.Root,
	}
	reportPath, reportErr := writeReport(result, path, inspection, backup)
	if reportErr != nil {
		return repairResult{}, errors.New(tr("err.report_write", reportErr, backup.Root))
	}
	result.ReportPath = reportPath
	return result, nil
}
