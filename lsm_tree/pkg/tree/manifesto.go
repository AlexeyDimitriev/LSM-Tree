package tree

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Manifesto struct {
	MLevels []ManifestoLevel `json:"mlevels"`
}

type ManifestoLevel struct {
	LevelNum int `json:"levelnum"`
	Files []string `json:"files"`
}

func FormManifesto(t *Tree) *Manifesto {
	m := &Manifesto{}
	for ind := 0; ind < len(t.Levels); ind++ {
		m.MLevels = append(m.MLevels, FormManifestoLevel(t.Levels[ind], ind))
	}
	return m
}

func FormManifestoLevel(level *Level, levelnum int) ManifestoLevel {
	files := make([]string, 0)
	for ind := 0; ind < len(level.Components); ind++ {
		files = append(files, filepath.Join(GetLevelName(levelnum), level.Components[ind].Filename))
	}

	return ManifestoLevel{
		LevelNum: levelnum,
		Files: files,
	}
}

func OpenManifesto(dir string) *Manifesto {
 	path := filepath.Join(dir, "manifesto.json")

 	if _, err := os.Stat(path); os.IsNotExist(err) {
		return &Manifesto{
			MLevels: make([]ManifestoLevel, 0),
		}
 	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	var m Manifesto
	if err := json.Unmarshal(data, &m); err != nil {
		return nil
	}

 	return &m
}

func SaveManifesto(dir string, m *Manifesto) error {
	tmp := filepath.Join(dir, "manifesto.json.tmp")
	final := filepath.Join(dir, "manifesto.json")

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}

	return os.Rename(tmp, final)
}
