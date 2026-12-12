package executor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Reservations are immutable. Even an incomplete reservation consumes the
// attempt. Committed implementation evidence records the outcome.
type attemptReservation struct {
	TaskID         string
	Revision       int
	Branch         string
	BaseCommit     string
	ContractSHA256 string
	ReservedAt     time.Time
}

func attemptPath(gitDir string, task Task) string {
	key := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", task.ID, task.Revision)))
	return filepath.Join(gitDir, "pfoundry-attempts", hex.EncodeToString(key[:])+".json")
}

func attemptConsumed(gitDir string, task Task) (bool, error) {
	_, err := os.Lstat(attemptPath(gitDir, task))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// reserveAttempt runs under the executor lock, before any agent invocation.
func reserveAttempt(gitDir, root, branch string, task Task) error {
	base, err := HeadCommit(root)
	if err != nil {
		return err
	}
	contract, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(currentTaskPath)))
	if err != nil {
		return err
	}
	digest := sha256.Sum256(contract)
	path := attemptPath(gitDir, task)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := syncDirectory(gitDir); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	record := attemptReservation{
		TaskID: task.ID, Revision: task.Revision, Branch: branch,
		BaseCommit: base, ContractSHA256: hex.EncodeToString(digest[:]),
		ReservedAt: time.Now().UTC(),
	}
	writeErr := json.NewEncoder(f).Encode(record)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return syncDirectory(dir)
}

func syncDirectory(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}
