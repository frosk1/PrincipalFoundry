package executor

import (
	"context"
	"testing"
)

func TestStrictTaskMetadata(t *testing.T) {
	for _, body := range []string{
		"task_id: TASK-0001\nrevision: 0\nstatus: READY\n",
		"task_id: TASK-0001\nrevision: nope\nstatus: READY\n",
		"task_id: TASK-0001\nrevision: 1\nstatus: BLOCKED\nstatus: READY\n",
		"task_id: TASK-0001\nrevision: 3\nmax_task_revision: 2\nstatus: READY\n",
		"task_id: not-a-task\nrevision: 1\nstatus: READY\n",
		"status: READY\n",
	} {
		root := t.TempDir()
		writeFactoryFile(t, root, currentTaskPath, "---\n"+body+"---\n")
		if _, err := ParseTask(root); err == nil {
			t.Errorf("accepted invalid metadata: %q", body)
		}
	}
}

func TestNestedMetadataCannotOverrideStatus(t *testing.T) {
	root := t.TempDir()
	writeFactoryFile(t, root, currentTaskPath, "---\ntask_id: TASK-0001\nstatus: BLOCKED\nmetadata:\n  status: READY\n---\n")
	task, err := ParseTask(root)
	if err != nil || task.Status != taskStatusBlocked {
		t.Fatalf("task=%+v err=%v", task, err)
	}
}

func TestUnterminatedFrontmatter(t *testing.T) {
	if _, err := parseFrontmatter("---\nstatus: READY\n"); err == nil {
		t.Fatal("accepted unterminated frontmatter")
	}
}

func TestContradictoryReadyStateCannotLaunch(t *testing.T) {
	f := newFixture(t)
	f.setupAutonomous("TASK-0001", 1)
	f.write(factoryStatePath, "---\nphase: AUTONOMOUS\ncurrent_task: TASK-0002\n---\n")
	f.commit("contradictory state")
	f.git("push", "origin", "main")
	calls := 0
	_, err := Tick(context.Background(), TickConfig{Dir: f.dir, Runner: noopRunner(&calls)})
	if err == nil || calls != 0 {
		t.Fatalf("contradictory state: calls=%d err=%v", calls, err)
	}
}
