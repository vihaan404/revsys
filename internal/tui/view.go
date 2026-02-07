package tui

import (
	"fmt"
	"time"

	"github.com/vihaan404/revsys/internal/core"

	"github.com/charmbracelet/lipgloss"
)

var (
	colorRed      = lipgloss.Color("#FF4C4C")
	colorGold     = lipgloss.Color("#FFD700")
	colorDim      = lipgloss.Color("#626262")
	colorSelected = lipgloss.Color("#AD58B8") // Purple for mystery

	styleNormal    = lipgloss.NewStyle()
	styleCorrupted = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	styleHighSeq   = lipgloss.NewStyle().Foreground(colorGold).Bold(true)
	styleDim       = lipgloss.NewStyle().Foreground(colorDim)
	styleCursor    = lipgloss.NewStyle().Foreground(colorSelected).Bold(true)
)

func renderItem(b core.Beyonder, isSelected bool) string {
	cursor := "  "
	if isSelected {
		cursor = "> "
	}

	// Topic Style
	topicStyle := styleNormal
	if b.IsCorrupted() {
		topicStyle = styleCorrupted
	} else if b.Sequence <= 4 {
		topicStyle = styleHighSeq
	}

	// Compose Line
	cursorRender := styleCursor.Render(cursor)
	topicRender := topicStyle.Render(fmt.Sprintf("%-30s", b.Topic))
	tagRender := styleDim.Render(fmt.Sprintf("[%s]", b.Tag))
	seqRender := styleDim.Render(fmt.Sprintf("Seq %d", b.Sequence))

	// Time relative
	timeLeft := time.Until(b.NextReview)
	timeStr := ""
	if timeLeft < 0 {
		timeStr = styleCorrupted.Render("CORRUPTED")
	} else {
		timeStr = styleDim.Render(fmt.Sprintf("Due in %dh", int(timeLeft.Hours())))
	}

	return fmt.Sprintf("%s%s %s %s %s", cursorRender, topicRender, tagRender, seqRender, timeStr)
}
