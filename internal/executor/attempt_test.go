package executor

import (
	"context"
	"errors"
	"io"
	"testing"
)

func TestFailedAttemptIsNotRelaunched(t *testing.T) {
	f := newFixture(t)
	f.setupAutonomous("TASK-0001", 1)
	calls := 0
	runner := RunnerFunc(func(context.Context, string, []string, io.Writer, io.Writer) error {
		calls++
		return errors.New("interrupted")
	})
	if _, err := Tick(context.Background(), TickConfig{Dir: f.dir, Runner: runner}); err == nil {
		t.Fatal("expected failure")
	}
	report, err := Status(f.dir, "origin")
	if err != nil || report.State != StateAttemptConsumed {
		t.Fatalf("report=%+v err=%v", report, err)
	}
	result, err := Tick(context.Background(), TickConfig{Dir: f.dir, Runner: runner})
	if err != nil || result.State != StateAttemptConsumed || calls != 1 {
		t.Fatalf("result=%+v calls=%d err=%v", result, calls, err)
	}
}

func TestReservedAttemptSurvivesProcessLoss(t *testing.T) {
	f := newFixture(t)
	f.setupAutonomous("TASK-0001", 1)
	gitDir, err := GitDir(f.dir)
	if err != nil {
		t.Fatal(err)
	}
	task, err := ParseTask(f.dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := reserveAttempt(gitDir, f.dir, "main", task); err != nil {
		t.Fatal(err)
	}
	calls := 0
	result, err := Tick(context.Background(), TickConfig{Dir: f.dir, Runner: noopRunner(&calls)})
	if err != nil || result.State != StateAttemptConsumed || calls != 0 {
		t.Fatalf("result=%+v calls=%d err=%v", result, calls, err)
	}
	f.write(currentTaskPath, "---\ntask_id: TASK-0001\nrevision: 2\nstatus: READY\n---\n")
	f.commit("architect: authorize revision 2")
	f.git("push", "origin", "main")
	_, err = Tick(context.Background(), TickConfig{Dir: f.dir, Runner: noopRunner(&calls)})
	if err == nil || calls != 1 {
		t.Fatalf("new revision not invoked: calls=%d err=%v", calls, err)
	}
}
