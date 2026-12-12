// This file renders drawn questions with labeled, terminal-aware colored fields.
package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"prepdeck/internal/util"
)

// printSessionQuestionHeader colors the question number and its completion status.
func printSessionQuestionHeader(output io.Writer, number int, completed bool) error {
	writer := colorprofile.NewWriter(output, os.Environ())
	if os.Getenv("NO_COLOR") != "" {
		writer.Profile = colorprofile.NoTTY
	}
	heading := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("75"))
	status, color := "Pending", "214"
	if completed {
		status, color = "Completed", "114"
	}
	statusStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	_, err := fmt.Fprintf(writer, "%s\n%s %s\n",
		heading.Render(fmt.Sprintf("Question %d", number)),
		statusStyle.Bold(true).Render("Status:"), statusStyle.Render(status))
	return err
}

// printQuestion writes each question field on a labeled line with its own color.
func printQuestion(output io.Writer, question util.Question) error {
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
