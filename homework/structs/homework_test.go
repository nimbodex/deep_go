package main

import (
	"math"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
)

type Option func(*GamePerson)

const (
	manaShift, manaBits         = 0, 10
	healthShift, healthBits     = 10, 10
	respectShift, respectBits   = 20, 4
	strengthShift, strengthBits = 24, 4
	expShift, expBits           = 28, 4
)

const (
	levelShift, levelBits     = 0, 4
	typeShift, typeBits       = 4, 2
	houseShift                = 6
	gunShift                  = 7
	familyShift               = 8
	nameLenShift, nameLenBits = 9, 6
)

const maxNameLen = 42

type uintField interface{ ~uint16 | ~uint32 }

func getBits[T uintField](v T, shift, bits int) int {
	mask := T(1)<<bits - 1
	return int((v >> shift) & mask)
}

func setBits[T uintField](v *T, shift, bits, value int) {
	mask := (T(1)<<bits - 1) << shift
	*v = (*v &^ mask) | (T(value)<<shift)&mask
}

func getFlag[T uintField](v T, shift int) bool {
	return v&(T(1)<<shift) != 0
}

func setFlag[T uintField](v *T, shift int) {
	*v |= T(1) << shift
}

const (
	BuilderGamePersonType = iota
	BlacksmithGamePersonType
	WarriorGamePersonType
)

type GamePerson struct {
	x, y, z int32
	gold    int32
	stats   uint32
	flags   uint16
	name    [maxNameLen]byte
}

func NewGamePerson(options ...Option) GamePerson {
	var person GamePerson
	for _, opt := range options {
		opt(&person)
	}
	return person
}

func WithName(name string) func(*GamePerson) {
	return func(p *GamePerson) {
		n := copy(p.name[:], name)
		setBits(&p.flags, nameLenShift, nameLenBits, n)
	}
}

func WithCoordinates(x, y, z int) func(*GamePerson) {
	return func(p *GamePerson) {
		p.x, p.y, p.z = int32(x), int32(y), int32(z)
	}
}

func WithGold(gold int) func(*GamePerson) {
	return func(p *GamePerson) {
		p.gold = int32(gold)
	}
}

func WithMana(mana int) func(*GamePerson) {
	return func(p *GamePerson) {
		setBits(&p.stats, manaShift, manaBits, mana)
	}
}

func WithHealth(health int) func(*GamePerson) {
	return func(p *GamePerson) {
		setBits(&p.stats, healthShift, healthBits, health)
	}
}

func WithRespect(respect int) func(*GamePerson) {
	return func(p *GamePerson) {
		setBits(&p.stats, respectShift, respectBits, respect)
	}
}

func WithStrength(strength int) func(*GamePerson) {
	return func(p *GamePerson) {
		setBits(&p.stats, strengthShift, strengthBits, strength)
	}
}

func WithExperience(experience int) func(*GamePerson) {
	return func(p *GamePerson) {
		setBits(&p.stats, expShift, expBits, experience)
	}
}

func WithLevel(level int) func(*GamePerson) {
	return func(p *GamePerson) {
		setBits(&p.flags, levelShift, levelBits, level)
	}
}

func WithType(personType int) func(*GamePerson) {
	return func(p *GamePerson) {
		setBits(&p.flags, typeShift, typeBits, personType)
	}
}

func WithHouse() func(*GamePerson) {
	return func(p *GamePerson) {
		setFlag(&p.flags, houseShift)
	}
}

func WithGun() func(*GamePerson) {
	return func(p *GamePerson) {
		setFlag(&p.flags, gunShift)
	}
}

func WithFamily() func(*GamePerson) {
	return func(p *GamePerson) {
		setFlag(&p.flags, familyShift)
	}
}

func (p *GamePerson) Name() string {
	n := getBits(p.flags, nameLenShift, nameLenBits)
	return string(p.name[:n])
}

func (p *GamePerson) X() int { return int(p.x) }
func (p *GamePerson) Y() int { return int(p.y) }
func (p *GamePerson) Z() int { return int(p.z) }

func (p *GamePerson) Gold() int { return int(p.gold) }

func (p *GamePerson) Mana() int {
	return getBits(p.stats, manaShift, manaBits)
}

func (p *GamePerson) Health() int {
	return getBits(p.stats, healthShift, healthBits)
}

func (p *GamePerson) Respect() int {
	return getBits(p.stats, respectShift, respectBits)
}

func (p *GamePerson) Strength() int {
	return getBits(p.stats, strengthShift, strengthBits)
}

func (p *GamePerson) Experience() int {
	return getBits(p.stats, expShift, expBits)
}

func (p *GamePerson) Level() int {
	return getBits(p.flags, levelShift, levelBits)
}

func (p *GamePerson) Type() int {
	return getBits(p.flags, typeShift, typeBits)
}

func (p *GamePerson) HasHouse() bool   { return getFlag(p.flags, houseShift) }
func (p *GamePerson) HasGun() bool     { return getFlag(p.flags, gunShift) }
func (p *GamePerson) HasFamilty() bool { return getFlag(p.flags, familyShift) }

func TestGamePerson(t *testing.T) {
	assert.LessOrEqual(t, unsafe.Sizeof(GamePerson{}), uintptr(64))

	const x, y, z = math.MinInt32, math.MaxInt32, 0
	const name = "aaaaaaaaaaaaa_bbbbbbbbbbbbb_cccccccccccccc"
	const personType = BuilderGamePersonType
	const gold = math.MaxInt32
	const mana = 1000
	const health = 1000
	const respect = 10
	const strength = 10
	const experience = 10
	const level = 10

	options := []Option{
		WithName(name),
		WithCoordinates(x, y, z),
		WithGold(gold),
		WithMana(mana),
		WithHealth(health),
		WithRespect(respect),
		WithStrength(strength),
		WithExperience(experience),
		WithLevel(level),
		WithHouse(),
		WithFamily(),
		WithType(personType),
	}

	person := NewGamePerson(options...)
	assert.Equal(t, name, person.Name())
	assert.Equal(t, x, person.X())
	assert.Equal(t, y, person.Y())
	assert.Equal(t, z, person.Z())
	assert.Equal(t, gold, person.Gold())
	assert.Equal(t, mana, person.Mana())
	assert.Equal(t, health, person.Health())
	assert.Equal(t, respect, person.Respect())
	assert.Equal(t, strength, person.Strength())
	assert.Equal(t, experience, person.Experience())
	assert.Equal(t, level, person.Level())
	assert.True(t, person.HasHouse())
	assert.True(t, person.HasFamilty())
	assert.False(t, person.HasGun())
	assert.Equal(t, personType, person.Type())
}
