package save

import (
	"encoding/json"
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/rng"
	"os"
	"path/filepath"
	"time"
)

// CurrentSaveVersion 5 adds narrative state: situation/event history,
// scheduled consequence chains and active arcs. Older saves load with zero
// values for these additive fields.
const CurrentSaveVersion = 5

// SaveMetadata provides basic header information for save slot lists.
type SaveMetadata struct {
	Version       int       `json:"version"`
	SavedAt       time.Time `json:"saved_at"`
	PlayerName    string    `json:"player_name"`
	CorpName      string    `json:"corp_name"`
	Year          int       `json:"year"`
	TotalWeeks    uint32    `json:"total_weeks"`
	Valuation     int64     `json:"valuation"`
	ScenarioTitle string    `json:"scenario_title"`
}

// SaveFile represents the complete serialized game file.
type SaveFile struct {
	Version  int           `json:"version"`
	Metadata SaveMetadata  `json:"metadata"`
	Date     calendar.Date `json:"date"`
	RNGState uint64        `json:"rng_state"`
	RNGInc   uint64        `json:"rng_inc"`
	World    *domain.World `json:"world"`
}

// GetSaveDir returns the default save directory, creating it if needed.
func GetSaveDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	saveDir := filepath.Join(homeDir, ".hegemon", "saves")
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create save directory: %w", err)
	}
	return saveDir, nil
}

// SaveGame serializes the world state into a file.
func SaveGame(filename string, w *domain.World, cal calendar.Date, prng *rng.PRNG, scenarioTitle string) error {
	saveDir, err := GetSaveDir()
	if err != nil {
		return err
	}

	fullPath := filepath.Join(saveDir, filename)

	player := w.GetPlayer()
	corp := w.GetPlayerCorp()

	pName := "Unknown"
	if player != nil {
		pName = player.FullName()
	}
	cName := "None"
	var val int64
	if corp != nil {
		cName = corp.Name
		val = corp.Valuation
	}

	saveData := SaveFile{
		Version: CurrentSaveVersion,
		Metadata: SaveMetadata{
			Version:       CurrentSaveVersion,
			SavedAt:       time.Now(),
			PlayerName:    pName,
			CorpName:      cName,
			Year:          cal.Year,
			TotalWeeks:    cal.TotalWeeks,
			Valuation:     val,
			ScenarioTitle: scenarioTitle,
		},
		Date:     cal,
		RNGState: prng.State(),
		RNGInc:   prng.Increment(),
		World:    w,
	}

	bytes, err := json.MarshalIndent(saveData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal save game: %w", err)
	}

	if err := os.WriteFile(fullPath, bytes, 0644); err != nil {
		return fmt.Errorf("failed to write save file %s: %w", fullPath, err)
	}

	return nil
}

// LoadGame reads and restores the game from a save file.
func LoadGame(filename string) (*domain.World, calendar.Date, *rng.PRNG, *SaveMetadata, error) {
	saveDir, err := GetSaveDir()
	if err != nil {
		return nil, calendar.Date{}, nil, nil, err
	}

	fullPath := filepath.Join(saveDir, filename)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, calendar.Date{}, nil, nil, fmt.Errorf("failed to read save file: %w", err)
	}

	var sf SaveFile
	if err := json.Unmarshal(data, &sf); err != nil {
		return nil, calendar.Date{}, nil, nil, fmt.Errorf("failed to parse save file: %w", err)
	}

	if sf.Version > CurrentSaveVersion {
		return nil, calendar.Date{}, nil, nil, fmt.Errorf("save file version %d is newer than supported version %d", sf.Version, CurrentSaveVersion)
	}

	prng := rng.New(sf.World.Seed)
	inc := sf.RNGInc
	if inc == 0 {
		// Saves written before schema v4 omitted the PCG stream selector.
		inc = prng.Increment()
	}
	prng.SetState(sf.RNGState, inc)

	return sf.World, sf.Date, prng, &sf.Metadata, nil
}

// ListSaves returns metadata for all available saves in the directory.
func ListSaves() ([]SaveMetadata, []string, error) {
	saveDir, err := GetSaveDir()
	if err != nil {
		return nil, nil, err
	}

	entries, err := os.ReadDir(saveDir)
	if err != nil {
		return nil, nil, err
	}

	var metaList []SaveMetadata
	var filenames []string

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		path := filepath.Join(saveDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var sf SaveFile
		if err := json.Unmarshal(data, &sf); err != nil {
			continue
		}
		metaList = append(metaList, sf.Metadata)
		filenames = append(filenames, entry.Name())
	}

	return metaList, filenames, nil
}
