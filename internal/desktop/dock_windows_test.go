package desktop

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/ushineko/fynedesygn/glance"
)

// Spec 121 R2, R19. Docking is offered on Windows, and the design system,
// which does it there, agrees.
func TestDockingIsOfferedOnWindows(t *testing.T) {
	assert.True(t, canDock())
	assert.True(t, glance.CanDock())
}
