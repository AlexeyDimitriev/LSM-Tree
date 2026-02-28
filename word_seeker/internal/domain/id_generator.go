package domain

import "strconv"

type IdGenerator struct {
	NextId int `json:"next_id"`
}

func NewIdGenerator() *IdGenerator {
	return &IdGenerator{
		NextId: 0,
	}
}

func RestoreIdGenerator(id int) *IdGenerator {
	return &IdGenerator{
		NextId: id,
	}
}

func (g *IdGenerator) GetIdString() string {
	id_int := g.NextId
	g.NextId += 1
	return strconv.FormatInt(int64(id_int), 10)
}

func (g *IdGenerator) GetIdInt() int {
	id_int := g.NextId
	g.NextId += 1
	return id_int
}
