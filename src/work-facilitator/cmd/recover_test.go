/*
Copyright © 2024 Jean Bordat bordat.jean@gmail.com
*/
package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"

	"spirit-dev/work-facilitator/work-facilitator/common"
	"spirit-dev/work-facilitator/work-facilitator/helper"
)

// setupRecoverTestRepo builds a throwaway git repository with a workflow
// branch, wires a fake origin (NewRepo needs a remote url), initializes the
// helper package state against it and defines the workflow in .git/config
// with the `current` pointer unset, as after a premature workflow exit.
func setupRecoverTestRepo(t *testing.T, wfName string, createBranch bool, checkoutBranch bool) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())

	dir := t.TempDir()
	r, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := r.Config()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Remotes["origin"] = &config.RemoteConfig{
		Name: "origin",
		URLs: []string{"https://git.example.com/group/repo.git"},
	}
	if err := r.SetConfig(cfg); err != nil {
		t.Fatal(err)
	}

	w, err := r.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("init\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Add("README.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Commit("init", &git.CommitOptions{
		Author: &object.Signature{Name: "test", Email: "test@example.com", When: time.Now()},
	}); err != nil {
		t.Fatal(err)
	}

	defaultBranch := "master"
	if cfg.Init.DefaultBranch != "" {
		defaultBranch = cfg.Init.DefaultBranch
	}

	if createBranch {
		if err := w.Checkout(&git.CheckoutOptions{Branch: plumbing.NewBranchReferenceName(wfName), Create: true}); err != nil {
			t.Fatal(err)
		}
	}
	if !checkoutBranch {
		if err := w.Checkout(&git.CheckoutOptions{Branch: plumbing.NewBranchReferenceName(defaultBranch)}); err != nil {
			t.Fatal(err)
		}
	}
	if checkoutBranch {
		if err := w.Checkout(&git.CheckoutOptions{Branch: plumbing.NewBranchReferenceName(wfName)}); err != nil {
			t.Fatal(err)
		}
	}

	t.Chdir(dir)

	helper.Quiet = true
	RootConfig = helper.NewConfig()
	RootRepo = helper.NewRepo(RootConfig)
	helper.Quiet = false

	helper.RepoConfigDefineWorkflow(RootConfig, common.Workflow{
		CurrentWork: wfName,
		BranchType:  "feature",
		CommitType:  "feat",
		Title:       "test workflow",
		Commit:      "test: ",
		RefBranch:   defaultBranch,
	})
	helper.RepoConfigDeleteCurrentWorkflow()
	helper.RepoConfigWrite()

	return dir
}

// persistedCurrentWorkflow reads the current workflow pointer from the
// .git/config file on disk, bypassing the helper in-memory state.
func persistedCurrentWorkflow(t *testing.T, dir string) string {
	t.Helper()
	r, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := r.Config()
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Raw.Section("workflowsetup").Option("current")
}

// headBranch returns the branch name HEAD points to.
func headBranch(t *testing.T, dir string) string {
	t.Helper()
	r, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatal(err)
	}
	head, err := r.Head()
	if err != nil {
		t.Fatal(err)
	}
	return head.Name().Short()
}

// Success when standing on the workflow branch: current pointer is set and
// persisted, git state (HEAD commit and branch) is untouched.
func TestRecoverSuccessOnBranch(t *testing.T) {
	dir := setupRecoverTestRepo(t, "wf-1", true, true)

	if err := verifyRecover("wf-1"); err != nil {
		t.Fatalf("Expected verification to pass on the workflow branch, got: %v", err)
	}

	applyRecover("wf-1")

	if got := persistedCurrentWorkflow(t, dir); got != "wf-1" {
		t.Errorf("Expected persisted current workflow 'wf-1', got '%s'", got)
	}
	if got := headBranch(t, dir); got != "wf-1" {
		t.Errorf("Expected HEAD still on branch 'wf-1', got '%s'", got)
	}
}

// Failure when checked out on another branch: error names the branch to
// checkout and the current workflow stays unset.
func TestRecoverFailsOnOtherBranch(t *testing.T) {
	dir := setupRecoverTestRepo(t, "wf-1", true, false)

	err := verifyRecover("wf-1")
	if err == nil {
		t.Fatal("Expected verification to fail on another branch")
	}
	if !strings.Contains(err.Error(), "wf-1") || !strings.Contains(err.Error(), "checkout") {
		t.Errorf("Expected error naming the branch to checkout, got: %v", err)
	}
	if got := persistedCurrentWorkflow(t, dir); got != "" {
		t.Errorf("Expected current workflow left unchanged, got '%s'", got)
	}
}

// Failure when the workflow does not exist in the repository configuration.
func TestRecoverFailsOnUnknownWorkflow(t *testing.T) {
	setupRecoverTestRepo(t, "wf-1", true, true)

	err := verifyRecover("wf-unknown")
	if err == nil {
		t.Fatal("Expected verification to fail for unknown workflow")
	}
	if !strings.Contains(err.Error(), "does not exist") || !strings.Contains(err.Error(), "list") {
		t.Errorf("Expected error listing the 'list' hint, got: %v", err)
	}
}

// Failure when the workflow branch does not exist locally.
func TestRecoverFailsOnMissingLocalBranch(t *testing.T) {
	setupRecoverTestRepo(t, "wf-1", false, false)

	err := verifyRecover("wf-1")
	if err == nil {
		t.Fatal("Expected verification to fail when branch is missing locally")
	}
	if !strings.Contains(err.Error(), "does not exist locally") {
		t.Errorf("Expected 'does not exist locally' error, got: %v", err)
	}
}
