package ssh

import (
	"errors"
	"fmt"
	"os"
)

// TransferReviewError flags an uncertain publication or cleanup. Stage is the
// temporary path on the receiving side. A retry must never delete that path.
type TransferReviewError struct {
	Stage string
	Err   error
}

// Error identifies the staged file even if the original operation was canceled.
func (e *TransferReviewError) Error() string {
	return fmt.Sprintf(
		"Check the destination and staging path %q before retrying. %v",
		e.Stage,
		e.Err,
	)
}

// Unwrap keeps the underlying transfer and cleanup errors available to callers.
func (e *TransferReviewError) Unwrap() error { return e.Err }

func removeStage(name string, remove func(string) error, cause error) error {
	err := remove(name)
	if err == nil || errors.Is(err, os.ErrNotExist) {
		return cause
	}
	return &TransferReviewError{
		Stage: name,
		Err:   errors.Join(cause, fmt.Errorf("could not confirm staging cleanup: %w", err)),
	}
}

// Standard SFTP rename can report a generic failure for a competing write.
// A lost response can also mean the rename succeeded. Never retry a rename
// or remove a final destination to try to recover.
func (s *SFTPClient) publishUpload(stage, remote string) error {
	client := s.sftpClient
	err := client.Rename(stage, remote)
	if err == nil {
		return nil
	}
	if _, check := client.Lstat(stage); check != nil {
		return &TransferReviewError{
			Stage: stage,
			Err:   fmt.Errorf("upload outcome unknown: %w", err),
		}
	}
	if _, check := client.Lstat(remote); check == nil {
		err = errors.Join(os.ErrExist, err)
	}
	return removeStage(stage, client.Remove, err)
}
