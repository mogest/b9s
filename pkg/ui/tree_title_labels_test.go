package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/vanderheijden86/b9s/pkg/model"
)

func titleLabelsTestTree(titleLabels bool) TreeModel {
	tree := NewTreeModel(testTheme())
	tree.titleLabels = titleLabels
	tree.SetSize(100, 10)
	tree.Build([]model.Issue{{
		ID:        "lab-1",
		Title:     "Demo the site",
		Labels:    []string{"website", "ops"},
		Status:    model.StatusOpen,
		IssueType: model.TypeTask,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}})
	return tree
}

func TestTreeTitleLabelsOffHidesLabels(t *testing.T) {
	tree := titleLabelsTestTree(false)

	if view := stripANSI(tree.View()); strings.Contains(view, "[website]") {
		t.Fatalf("labels shown with title_labels off:\n%s", view)
	}
}

func TestTreeTitleLabelsOnPrefixesTitle(t *testing.T) {
	tree := titleLabelsTestTree(true)

	if view := stripANSI(tree.View()); !strings.Contains(view, "[website] [ops] Demo the site") {
		t.Fatalf("title not prefixed with its labels:\n%s", view)
	}
}
