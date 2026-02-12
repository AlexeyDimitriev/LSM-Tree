package tree

import (
	"fmt"
	"os"
	"path/filepath"

	"BIS/lsm_tree/internal/disc_component"
	"BIS/lsm_tree/internal/memory_component"
	"BIS/lsm_tree/internal/types"
)

type Tree struct {
	Dir string
	MemComponent memorycomponent.MemoryComponent
	Levels []*Level
}

func NewTree(dir string) *Tree {
	return &Tree{
        Dir:  dir,
        MemComponent: memorycomponent.NewMapComponent(),
        Levels: make([]*Level, 0),
    }
}

func OpenTree(dir string) *Tree {
    m := OpenManifesto(dir)

    t := NewTree(dir)
    for _, lvl := range m.MLevels {
        level := NewLevel()
        for _, path := range lvl.Files {
            dc := disccomponent.OpenDiscComponent(
                filepath.Join(dir, path),
            )
            level.AddComponent(dc)
        }
        t.Levels = append(t.Levels, level)
    }

    return t
}

func (t *Tree) Close() {
	if t.MemComponent.Size() > 0 {
		new_level := false
		component_num := 0
		if len(t.Levels) == 0 {
			new_level = true
			t.Levels = append(t.Levels, NewLevel())
		} else {
			component_num = len(t.Levels[0].Components)
		}

		os.MkdirAll(filepath.Join(t.Dir, GetLevelName(0)), 0755)

		writer := disccomponent.NewWriter(filepath.Join(t.Dir, GetLevelName(0), fmt.Sprintf("comp-%d", component_num)))
		writer.MoveToDisc(t.MemComponent, new_level)
		t.MemComponent = memorycomponent.NewMapComponent()

		t.Levels[0].AddComponent(
			disccomponent.OpenDiscComponent(writer.Path),
		)

		t.Compaction()
	}

	m := FormManifesto(t)
	SaveManifesto(t.Dir, m)

	for _, l := range(t.Levels) {
		l.Close()
	}
}

func (t *Tree) Compaction() {
	for level_num := 0; level_num < len(t.Levels); level_num++ {
		if len(t.Levels[level_num].Components) == MaxLevelSize {
			os.MkdirAll(filepath.Join(t.Dir, GetLevelName(level_num + 1)), 0755)

			new_level := false
			if level_num == len(t.Levels) - 1{
				new_level = true
				t.Levels = append(t.Levels, NewLevel())
			}
			if new_level {
				t.Levels = append(t.Levels, NewLevel())
			}

			components := make([]*disccomponent.DiscComponent, 0)
			for ind := 0; ind < len(t.Levels[level_num].Components); ind++ {
				components = append(components, t.Levels[level_num].Components[ind])
				if t.Levels[level_num].Components[ind] == nil {
				}
			}

			component_num := 0
			if !new_level {
				component_num = len(t.Levels[level_num + 1].Components)
			}
			
			writer := disccomponent.NewWriter(filepath.Join(t.Dir, GetLevelName(level_num + 1), fmt.Sprintf("comp-%d", component_num)))
			writer.MergeDiscComponents(components, new_level)
			t.Levels[level_num].Clear()

			t.Levels[level_num + 1].AddComponent(
				disccomponent.OpenDiscComponent(writer.Path),
			)
		} else {
			break
		}
	}
}

func (t *Tree) Add(key string, value []byte) {
	t.MemComponent.Put(key, types.Content{Data: value, Tombstone: false})

	if t.MemComponent.Size() >= MemoryComponentMaxSize {
		os.MkdirAll(filepath.Join(t.Dir, GetLevelName(0)), 0755)

		new_level := false
		component_num := 0
		if len(t.Levels) == 0 {
			new_level = true
			t.Levels = append(t.Levels, NewLevel())
		} else {
			component_num = len(t.Levels[0].Components)
		}
		writer := disccomponent.NewWriter(filepath.Join(t.Dir, GetLevelName(0), fmt.Sprintf("comp-%d", component_num)))
		writer.MoveToDisc(t.MemComponent, new_level)
		t.MemComponent = memorycomponent.NewMapComponent()

		t.Levels[0].AddComponent(
			disccomponent.OpenDiscComponent(writer.Path),
		)

		t.Compaction()
	}
}

func (t *Tree) Delete(key string) {
	t.MemComponent.Put(key, types.Content{Data: make([]byte, 0), Tombstone: true})

	if t.MemComponent.Size() >= MemoryComponentMaxSize {
		os.MkdirAll(filepath.Join(t.Dir, GetLevelName(0)), 0755)

		new_level := false
		component_num := 0
		if len(t.Levels) == 0 {
			new_level = true
			t.Levels = append(t.Levels, NewLevel())
		} else {
			component_num = len(t.Levels[0].Components)
		}
		writer := disccomponent.NewWriter(filepath.Join(t.Dir, GetLevelName(0), fmt.Sprintf("comp-%d", component_num)))
		writer.MoveToDisc(t.MemComponent, new_level)
		t.MemComponent = memorycomponent.NewMapComponent()

		t.Levels[0].AddComponent(
			disccomponent.OpenDiscComponent(writer.Path),
		)

		t.Compaction()
	}
}

func (t *Tree) Get(key string) ([]byte, bool) {
	c, ok := t.MemComponent.Get(key)
	if ok {
		if c.Tombstone {
			return make([]byte, 0), false
		}
		return c.Data, true
	}

	for ind := 0; ind < len(t.Levels); ind++ {
		c, ok = t.Levels[ind].Get(key)
		if ok {
			if c.Tombstone {
				return make([]byte, 0), false
			}
			return c.Data, true
		}
	}

	return make([]byte, 0), false
}

func (t *Tree) GetRange(from string, to string) map[types.Key][]byte {
	found := make(map[types.Key]bool)
	base := make(map[types.Key][]byte)

	it := t.MemComponent.Iterator(from, to)
	for ; it.Valid(); it.Next() {
		found[it.Key()] = true
		if !it.Content().Tombstone {
			base[it.Key()] = it.Content().Data
		}
	}

	for ind := 0; ind < len(t.Levels); ind++ {
		level_base := t.Levels[ind].GetRange(from, to)

		for k, c := range(level_base) {
			if found[k] == false {
				found[k] = true
				if !c.Tombstone {
					base[k] = c.Data
				}
			}
		}
	}

	return base
}
