package gui

import (
	"context"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/hayami/internal/panel"
	"github.com/ushineko/hayami/internal/view"
)

type stubUsageSource struct{ sec view.Section }

func (s *stubUsageSource) Key() string                        { return view.UsageInfo.Key }
func (s *stubUsageSource) Interval() time.Duration            { return time.Minute }
func (s *stubUsageSource) Poll(context.Context) (bool, error) { return true, nil }
func (s *stubUsageSource) Section() view.Section              { return s.sec }
func (s *stubUsageSource) Data() any                          { return nil }

// Spec 126 R8: meters added or removed after the window is built appear and
// disappear live without requiring a restart (for example when toggling AG 3p).
func TestMetersGrowAndHideLiveOnDraw(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)

	one := view.Section{
		Key:   view.UsageInfo.Key,
		Title: view.UsageInfo.Title,
		Meters: []view.Meter{
			{Label: "AG gemini", Window: "5h", Fraction: 0.2, Caption: "5h:  20 %"},
		},
	}
	two := view.Section{
		Key:   view.UsageInfo.Key,
		Title: view.UsageInfo.Title,
		Meters: []view.Meter{
			{Label: "AG gemini", Window: "5h", Fraction: 0.2, Caption: "5h:  20 %"},
			{Label: "AG 3p", Window: "5h", Fraction: 0.1, Caption: "5h:  10 %"},
		},
	}

	src := &stubUsageSource{sec: one}
	p := New(a, Options{Sources: []panel.Source{src}})

	card := p.cards[view.UsageInfo.Key]
	require.Len(t, card.meters, 1)
	assert.True(t, card.meters[0].Object().Visible())

	// Growing from 1 meter to 2 adds and shows the second meter.
	p.Draw(view.UsageInfo.Key, two, true)
	require.Len(t, card.meters, 2)
	assert.True(t, card.meters[0].Object().Visible())
	assert.True(t, card.meters[1].Object().Visible())
	assert.InDelta(t, 0.1, card.meters[1].Fraction(), 1e-6)

	// Shrinking back from 2 meters to 1 hides the surplus meter.
	p.Draw(view.UsageInfo.Key, one, true)
	require.Len(t, card.meters, 2)
	assert.True(t, card.meters[0].Object().Visible())
	assert.False(t, card.meters[1].Object().Visible())
}
