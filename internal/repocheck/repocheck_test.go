// Package repocheck guards rules about the repository itself.
package repocheck

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

const root = "../.."

var hosted = regexp.MustCompile(`^(ubuntu|windows|macos)-(latest|\d+(\.\d+)?)(-arm)?$`)

// workflowProblems: this repository is public, so anyone can open a pull
// request that runs code. Every job must run on a throwaway machine that
// GitHub hosts.
func workflowProblems(data []byte) (problems []string) {
	var workflow struct {
		On   any `yaml:"on"`
		Jobs map[string]struct {
			Uses   string `yaml:"uses"`
			RunsOn any    `yaml:"runs-on"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		return []string{err.Error()}
	}
	if workflow.On == nil || len(workflow.Jobs) == 0 {
		return []string{"the workflow has no events or no jobs"}
	}
	for _, event := range []string{"pull_request_target", "workflow_run"} {
		if regexp.MustCompile(`\b` + event + `\b`).MatchString(fmt.Sprint(workflow.On)) {
			problems = append(problems, event+" gives outside pull requests access to this repository")
		}
	}
	for id, job := range workflow.Jobs {
		machine, _ := job.RunsOn.(string)
		switch {
		case job.Uses != "" && !strings.HasPrefix(job.Uses, "./"):
			problems = append(problems, "job "+id+" must not call a workflow from another repository")
		case job.Uses == "" && !hosted.MatchString(machine):
			problems = append(problems, "job "+id+" must name a GitHub-hosted machine in runs-on")
		}
	}
	return problems
}

func TestWorkflowsUseGitHubMachines(t *testing.T) {
	files, err := filepath.Glob(root + "/.github/workflows/*.y*ml")
	if err != nil || len(files) == 0 {
		t.Fatal("no workflows were found", err)
	}
	for _, file := range files {
		if problems := workflowProblems(read(t, file)); problems != nil {
			t.Errorf("%s: %s", file, strings.Join(problems, "; "))
		}
	}
	for _, bad := range []string{
		"on: push\njobs: {a: {runs-on: self-hosted}}",
		"on: push\njobs: {a: {runs-on: [self-hosted, linux]}}",
		"on: push\njobs: {a: {runs-on: '${{ inputs.machine }}'}}",
		"on: push\njobs: {a: {runs-on: {group: x}}}",
		"on: push\njobs: {a: {uses: other/repository/.github/workflows/a.yml@main}}",
		"on: [push, pull_request_target]\njobs: {a: {runs-on: ubuntu-latest}}",
		"on: {workflow_run: {}}\njobs: {a: {runs-on: ubuntu-latest}}",
		"on: pull_request_target\njobs: {a: {runs-on: ubuntu-latest}}",
	} {
		if workflowProblems([]byte(bad)) == nil {
			t.Errorf("accepted:\n%s", bad)
		}
	}
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestReviewGuidance(t *testing.T) {
	for _, name := range []string{"AGENTS.md", ".agents/README.md", ".ollama/modelfile", ".ollama/system-prompt.md"} {
		text := strings.Join(strings.Fields(string(read(t, filepath.Join(root, name)))), " ")
		for _, want := range []string{"make review", "private review", "succeeds", "user explicitly approves the push"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s must say %q", name, want)
			}
		}
	}
	if !slices.Contains(strings.Split(string(read(t, root+"/CLAUDE.md")), "\n"), "@AGENTS.md") {
		t.Error("CLAUDE.md must import AGENTS.md")
	}
	makefile := string(read(t, root+"/Makefile"))
	for target, action := range map[string]string{"review": "start", "review-stop": "stop", "review-status": "status"} {
		want := "\n" + target + ":\n" +
			"\t@command -v shakedko-review >/dev/null || { echo \"Private review tooling is not installed.\" >&2; exit 2; }\n" +
			"\t@shakedko-review " + action + " \"$(CURDIR)\"\n\n"
		if !strings.Contains(makefile, want) {
			t.Errorf("the %s target must stay a plain call of the review helper", target)
		}
	}
}
