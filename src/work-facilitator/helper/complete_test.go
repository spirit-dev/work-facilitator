/*
Copyright © 2024 Jean Bordat bordat.jean@gmail.com
*/
package helper

import (
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func TestCompleteWorkflowNames(t *testing.T) {
	tests := []struct {
		name       string
		worklist   []string
		toComplete string
		want       []string
	}{
		{"empty worklist", []string{}, "", nil},
		{"nil worklist", nil, "", nil},
		{"populated no filter", []string{"wf-a", "wf-b"}, "", []string{"wf-a", "wf-b"}},
		{"populated prefix filter", []string{"wf-a", "wf-b"}, "wf", []string{"wf-a", "wf-b"}},
		{"populated single match", []string{"wf-a", "wf-b"}, "wf-b", []string{"wf-b"}},
		{"no match", []string{"wf-a"}, "zzz", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, directive := CompleteWorkflowNames(tt.worklist)(nil, nil, tt.toComplete)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			if directive != cobra.ShellCompDirectiveNoFileComp {
				t.Errorf("directive = %v, want NoFileComp", directive)
			}
		})
	}
}

func TestCompleteBranchTypes(t *testing.T) {
	tests := []struct {
		name       string
		types      []string
		toComplete string
		want       []string
	}{
		{"empty config", []string{}, "", nil},
		{"populated", []string{"feature", "fix", "hotfix"}, "f", []string{"feature", "fix"}},
		{"exact match", []string{"feature", "fix"}, "fix", []string{"fix"}},
		{"no match", []string{"feature"}, "z", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, directive := CompleteBranchTypes(tt.types)(nil, nil, tt.toComplete)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			if directive != cobra.ShellCompDirectiveNoFileComp {
				t.Errorf("directive = %v, want NoFileComp", directive)
			}
		})
	}
}

func TestCompleteCommitTypes(t *testing.T) {
	tests := []struct {
		name       string
		types      []string
		toComplete string
		want       []string
	}{
		{"empty config", []string{}, "", nil},
		{"populated", []string{"feat", "chore"}, "", []string{"feat", "chore"}},
		{"prefix match", []string{"feat", "chore"}, "ch", []string{"chore"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, directive := CompleteCommitTypes(tt.types)(nil, nil, tt.toComplete)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			if directive != cobra.ShellCompDirectiveNoFileComp {
				t.Errorf("directive = %v, want NoFileComp", directive)
			}
		})
	}
}

func TestAtPosition(t *testing.T) {
	inner := CompleteBranchTypes([]string{"feature"})

	got, _ := AtPosition(2, inner)(nil, []string{"a", "b"}, "f")
	if !reflect.DeepEqual(got, []string{"feature"}) {
		t.Errorf("at position 2: got %v, want [feature]", got)
	}

	got, _ = AtPosition(2, inner)(nil, []string{"a"}, "f")
	if got != nil {
		t.Errorf("wrong position: got %v, want nil", got)
	}

	got, _ = AtPosition(2, inner)(nil, []string{"a", "b", "c"}, "f")
	if got != nil {
		t.Errorf("past position: got %v, want nil", got)
	}
}
