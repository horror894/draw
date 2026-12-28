package main

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestDragOutsideCanvas(t *testing.T) {
	m := &model{}
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 3, Height: 2})
	m.Update(tea.MouseMsg{Type: tea.MouseLeft, X: 2, Y: 1})
	if m.canvas[1][2] == "" {
		t.Fatal("expected a mark in the last column")
	}
	before := m.View()
	m.Update(tea.MouseMsg{Type: tea.MouseLeft, X: 3, Y: 1})
	m.Update(tea.MouseMsg{Type: tea.MouseLeft, X: -1, Y: 0})
	m.Update(tea.MouseMsg{Type: tea.MouseRight, X: 1, Y: 1})
	m.Update(tea.MouseMsg{Type: tea.MouseRight, X: 1, Y: 2})
	m.Update(tea.MouseMsg{Type: tea.MouseRelease, X: 1, Y: 2})
	if m.anchorIsSet() {
		t.Fatal("release outside the canvas left the anchor set")
	}
	if m.View() != before {
		t.Fatal("drawing outside the canvas changed its contents")
	}
}
