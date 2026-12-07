// This file renders drawn questions with labeled, terminal-aware colored fields.
package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"prepdeck/internal/draw"
)

// printQuestion writes each question field on a labeled line with its own color.
func printQuestion(output io.Writer, question draw.Question) error {
	writer := colorprofile.NewWriter(output, os.Environ())
	if os.Getenv("NO_COLOR") != "" {
		writer.Profile = colorprofile.NoTTY
	}
	fields := [][3]string{
		{"Title", question.Title, "99"},
		{"Category", question.Category, "75"},
		{"Topic", question.Topic, "80"},
		{"Difficulty", question.Difficulty, "214"},
		{"Estimated time", fmt.Sprintf("%d minutes", question.EstimatedMinutes), "111"},
		{"Description", strings.Join(strings.Fields(question.Description), " "), "252"},
		{"Link", question.URL, "114"},
	}
	for _, field := range fields {
		style := lipgloss.NewStyle().Foreground(lipgloss.Color(field[2]))
		label := style.Bold(true).Render(field[0] + ":")
		if _, err := fmt.Fprintf(writer, "%s %s\n", label, style.Render(field[1])); err != nil {
			return err
		}
	}
	return nil
}
