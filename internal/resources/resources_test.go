package resources_test

import (
	"os"
	"testing"

	"github.com/jdow/turdsweeper/internal/resources"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestMain(m *testing.M) {
	test.NewApp()
	os.Exit(m.Run())
}

var icons = []struct {
	name string
	icon fyne.Resource
}{
	{"flag", resources.FlagIcon},
	{"maybe", resources.MaybeIcon},
	{"sad", resources.SadIcon},
	{"check", resources.CheckIcon},
	{"fail", resources.FailIcon},
	{"one", resources.OneIcon},
	{"two", resources.TwoIcon},
	{"three", resources.ThreeIcon},
	{"four", resources.FourIcon},
	{"five", resources.FiveIcon},
	{"six", resources.SixIcon},
	{"seven", resources.SevenIcon},
	{"eight", resources.EightIcon},
}

func TestIconsLoaded(t *testing.T) {
	for _, tt := range icons {
		t.Run(tt.name, func(t *testing.T) {
			if tt.icon == nil {
				t.Fatal("icon is nil")
			}
			if tt.icon.Name() != tt.name {
				t.Errorf("icon name = %q, want %q", tt.icon.Name(), tt.name)
			}
			if len(tt.icon.Content()) == 0 {
				t.Error("icon has no content")
			}
		})
	}
}

func BenchmarkIconAccess(b *testing.B) {
	for range b.N {
		_ = resources.SadIcon
		_ = resources.FlagIcon
		_ = resources.MaybeIcon
	}
}
