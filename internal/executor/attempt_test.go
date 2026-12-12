package executor

import "testing"

func TestAttemptReservationPersists(t *testing.T) {
	dir := t.TempDir()
	task := Task{ID: "TASK-0042", Revision: 1}
	if err := reserveAttempt(dir, "main", task); err != nil {
		t.Fatal(err)
	}
	if err := reserveAttempt(dir, "main", task); err == nil {
		t.Fatal("duplicate attempt permitted")
	}
	task.Revision++
	if err := reserveAttempt(dir, "main", task); err != nil {
		t.Fatal(err)
	}
}

func TestStrictControlMetadata(t *testing.T) {
	for _, input := range []string{
		"---\nrevision: 1\nrevision: 2\n---\n",
		"---\nstatus: READY\n",
	} {
		if _, err := parseStrictFrontmatter(input); err == nil {
			t.Fatalf("accepted malformed metadata: %q", input)
		}
	}
	for _, revision := range []string{"0", "-1", "abc"} {
		if err := validateRevision(revision); err == nil {
			t.Fatalf("accepted invalid revision %q", revision)
		}
	}
}
