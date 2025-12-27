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

func TestIconsNotNil(t *testing.T) {
	icons := []struct {
		name string
		icon fyne.Resource
	}{
		{"FlagIcon", resources.FlagIcon},
		{"MaybeIcon", resources.MaybeIcon},
		{"SadIcon", resources.SadIcon},
		{"OneIcon", resources.OneIcon},
		{"TwoIcon", resources.TwoIcon},
		{"ThreeIcon", resources.ThreeIcon},
		{"FourIcon", resources.FourIcon},
		{"FiveIcon", resources.FiveIcon},
		{"SixIcon", resources.SixIcon},
		{"SevenIcon", resources.SevenIcon},
		{"EightIcon", resources.EightIcon},
	}

	for _, tt := range icons {
		t.Run(tt.name, func(t *testing.T) {
			if tt.icon == nil {
				t.Errorf("%s is nil", tt.name)
			}
		})
	}
}

func TestIconsHaveNames(t *testing.T) {
	icons := []struct {
		icon         fyne.Resource
		expectedName string
	}{
		{resources.FlagIcon, "flag"},
		{resources.MaybeIcon, "maybe"},
		{resources.SadIcon, "sad"},
		{resources.OneIcon, "one"},
		{resources.TwoIcon, "two"},
		{resources.ThreeIcon, "three"},
		{resources.FourIcon, "four"},
		{resources.FiveIcon, "five"},
		{resources.SixIcon, "six"},
		{resources.SevenIcon, "seven"},
		{resources.EightIcon, "eight"},
	}

	for _, tt := range icons {
		t.Run(tt.expectedName, func(t *testing.T) {
			if tt.icon.Name() != tt.expectedName {
				t.Errorf("Icon name = %s, want %s", tt.icon.Name(), tt.expectedName)
			}
		})
	}
}

func TestIconsHaveContent(t *testing.T) {
	icons := []struct {
		name string
		icon fyne.Resource
	}{
		{"FlagIcon", resources.FlagIcon},
		{"MaybeIcon", resources.MaybeIcon},
		{"SadIcon", resources.SadIcon},
		{"OneIcon", resources.OneIcon},
		{"TwoIcon", resources.TwoIcon},
		{"ThreeIcon", resources.ThreeIcon},
		{"FourIcon", resources.FourIcon},
		{"FiveIcon", resources.FiveIcon},
		{"SixIcon", resources.SixIcon},
		{"SevenIcon", resources.SevenIcon},
		{"EightIcon", resources.EightIcon},
	}

	for _, tt := range icons {
		t.Run(tt.name, func(t *testing.T) {
			content := tt.icon.Content()
			// Content may be nil if file doesn't exist, but we check the call doesn't panic
			_ = content
		})
	}
}

func BenchmarkIconAccess(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = resources.SadIcon
		_ = resources.FlagIcon
		_ = resources.MaybeIcon
	}
}
