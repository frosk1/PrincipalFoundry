package executor

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Control-file paths relative to the repository root.
const (
	factoryStatePath         = ".factory/FACTORY_STATE.md"
	currentTaskPath          = ".factory/CURRENT_TASK.md"
	implementationReportPath = ".factory/IMPLEMENTATION_REPORT.md"
)

// taskIDPattern extracts a task identifier such as TASK-0012 from a document.
var taskIDPattern = regexp.MustCompile(`^TASK-[0-9]+package executor

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Control-file paths relative to the repository root.
const (
	factoryStatePath         = ".factory/FACTORY_STATE.md"
	currentTaskPath          = ".factory/CURRENT_TASK.md"
	implementationReportPath = ".factory/IMPLEMENTATION_REPORT.md"
)

// taskIDPattern extracts a task identifier such as TASK-0012 from a document.
)
var taskHeadingPattern = regexp.MustCompile(`(?m)^# (TASK-[0-9]+)(?:[ \t]|$)`)

// FactoryState is the parsed .factory/FACTORY_STATE.md control file.
type FactoryState struct {
	Phase           string
	Architect       string
	Executor        string
	CurrentTask     string
	CurrentRevision int
	CurrentStatus   string
}

// Task is the parsed .factory/CURRENT_TASK.md control file.
type Task struct {
	Present  bool
	ID       string
	Revision int
	Status   string
}

// Evidence is the parsed .factory/IMPLEMENTATION_REPORT.md executor evidence.
type Evidence struct {
	Present      bool
	TaskID       string
	Revision     int
	Status       string
	ResultCommit string
}

func readControlFile(root, rel string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ParseFactoryState reads and parses .factory/FACTORY_STATE.md.
func ParseFactoryState(root string) (FactoryState, error) {
	content, err := readControlFile(root, factoryStatePath)
	if err != nil {
		return FactoryState{}, err
	}
	fields, err := parseFrontmatter(content)
	if err != nil {
		return FactoryState{}, err
	}
	if strings.TrimSpace(fields["phase"]) == "" {
		return FactoryState{}, fmt.Errorf("factory phase is missing")
	}
	var revision int
	if fields["current_task_revision"] != "" {
		revision, err = parseRevision(fields["current_task_revision"])
		if err != nil {
			return FactoryState{}, err
		}
	}
	return FactoryState{
		Phase:           strings.ToUpper(strings.TrimSpace(fields["phase"])),
		Architect:       strings.TrimSpace(fields["architect"]),
		Executor:        strings.TrimSpace(fields["executor"]),
		CurrentTask:     strings.ToUpper(strings.TrimSpace(fields["current_task"])),
		CurrentRevision: revision,
		CurrentStatus:   strings.ToUpper(strings.TrimSpace(fields["current_task_status"])),
	}, nil
}

// ParseTask reads and parses .factory/CURRENT_TASK.md. When the frontmatter does
// not carry a task_id, it is derived from the task title so that existing task
// documents remain usable.
func ParseTask(root string) (Task, error) {
	content, err := readControlFile(root, currentTaskPath)
	if err != nil {
		return Task{}, err
	}
	fields, err := parseFrontmatter(content)
	if err != nil {
		return Task{}, err
	}
	revision, err := parseRevision(fields["revision"])
	if err != nil {
		return Task{}, err
	}

	task := Task{
		ID:       strings.ToUpper(strings.TrimSpace(fields["task_id"])),
		Revision: revision,
		Status:   strings.ToUpper(strings.TrimSpace(fields["status"])),
	}
	if task.ID == "" {
		if match := taskHeadingPattern.FindStringSubmatch(content); len(match) > 1 {
			task.ID = match[1]
		}
	}
	if task.ID != "" {
		if !taskIDPattern.MatchString(task.ID) {
			return Task{}, fmt.Errorf("invalid task_id %q", task.ID)
		}
		task.Present = true
	}
	if task.Status == taskStatusReady {
		if !task.Present {
			return Task{}, fmt.Errorf("READY task has no task_id")
		}
		if value := fields["max_task_revision"]; value != "" {
			max, err := parseRevision(value)
			if err != nil {
				return Task{}, err
			}
			if task.Revision > max {
				return Task{}, fmt.Errorf("task revision exceeds max_task_revision")
			}
		}
	}
	return task, nil
}

// ParseEvidence reads and parses .factory/IMPLEMENTATION_REPORT.md.
func ParseEvidence(root string) (Evidence, error) {
	content, err := readControlFile(root, implementationReportPath)
	if err != nil {
		return Evidence{}, err
	}
	fields, err := parseFrontmatter(content)
	if err != nil {
		return Evidence{}, err
	}
	revision, err := parseRevision(fields["revision"])
	if err != nil {
		return Evidence{}, err
	}

	evidence := Evidence{
		TaskID:       strings.ToUpper(strings.TrimSpace(fields["task_id"])),
		Revision:     revision,
		Status:       strings.ToUpper(strings.TrimSpace(fields["status"])),
		ResultCommit: strings.TrimSpace(fields["result_commit"]),
	}
	if (evidence.TaskID == "") != (evidence.Status == "") {
		return Evidence{}, fmt.Errorf("incomplete evidence identity or status")
	}
	if evidence.TaskID != "" && evidence.Status != "" {
		if !taskIDPattern.MatchString(evidence.TaskID) {
			return Evidence{}, fmt.Errorf("invalid evidence task_id %q", evidence.TaskID)
		}
		evidence.Present = true
	}
	return evidence, nil
}

// Matches reports whether the evidence identifies the given task and revision.
func (e Evidence) Matches(task Task) bool {
	return e.Present && task.Present && e.TaskID == task.ID && e.Revision == task.Revision
}

func parseRevision(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 1, nil // legacy omitted revision
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("invalid revision %q", value)
	}
	return n, nil
}
