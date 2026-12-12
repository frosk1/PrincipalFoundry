package executor

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

// reserveAttempt consumes an attempt before dispatch. Reservations deliberately
// survive failures and restarts. A new authorized revision is required to retry.
// This is local to the checkout; it is not a distributed execution guarantee.
func reserveAttempt(gitDir, branch string, task Task) error {
	dir := filepath.Join(gitDir, "pfoundry-attempts")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	key := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%d", branch, task.ID, task.Revision)))
	path := filepath.Join(dir, fmt.Sprintf("%x", key))
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		return fmt.Errorf("attempt already reserved for %s; inspect prior execution and authorize a new revision", taskRefFromTask(task))
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "%s %s\n", branch, taskRefFromTask(task))
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
