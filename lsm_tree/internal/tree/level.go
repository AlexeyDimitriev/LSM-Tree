package tree

import (
	"fmt"

	"BIS/lsm_tree/internal/types"
	"BIS/lsm_tree/internal/disc_component"
)

type Level struct {
	Components []*disccomponent.DiscComponent
}

func NewLevel() *Level {
	return &Level{}
}

func (l *Level) AddComponent(dc *disccomponent.DiscComponent) {
	l.Components = append(l.Components, dc)
}

func (l *Level) Get(key types.Key) (types.Content, bool) {
	for ind := len(l.Components) - 1; ind >= 0; ind-- {
		c, ok := l.Components[ind].Get(key)
		if ok {
			return c, ok
		}
	}
	return types.Content{}, false
}

func (l *Level) GetRange(from types.Key, to types.Key) (map[types.Key]types.Content) {
	res := make(map[types.Key]types.Content)
	for ind := 0; ind < len(l.Components); ind++ {
		it := l.Components[ind].Iterator(from, to)
		for ; it.Valid(); it.Next() {
			res[it.Key()] = it.Content()
		}
	}
	return res
}

func (l *Level) Close() {
	for ind := 0; ind < len(l.Components); ind++ {
		l.Components[ind].Close()
	}
	l.Components = make([]*disccomponent.DiscComponent, 0)
}

func (l *Level) Clear() {
	for ind := 0; ind < len(l.Components); ind++ {
		l.Components[ind].Clear()
	}
	l.Components = make([]*disccomponent.DiscComponent, 0)
}

func GetLevelName(levelnum int) string {
	return fmt.Sprintf("level-%d", levelnum)
}
