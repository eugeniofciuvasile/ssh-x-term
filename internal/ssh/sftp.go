package ssh

import (
	"context"
	"errors"
	"fmt"
	"os"
	remotePath "path"
	"sort"
	"time"

	"github.com/pkg/sftp"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// FileInfo represents a file or directory with extended metadata.
type FileInfo struct {
	Name    string
	Size    int64
	IsDir   bool
	Mode    string
	ModTime time.Time // Modification time
	Perm    string    // Permission string (e.g. drwxr-xr-x)
	Owner   string    // UID or Owner Name
	Group   string    // GID or Group Name
}

// SFTPClient wraps an SFTP client connection.
type SFTPClient struct {
	sshClient  *Client
	sftpClient *sftp.Client
}

// NewSFTPClient creates a new SFTP client connection.
func NewSFTPClient(connConfig config.SSHConnection) (*SFTPClient, error) {
	return NewSFTPClientContext(context.Background(), connConfig)
}

// NewSFTPClientContext allows cancellation during authentication and
// subsystem initialization without closing a successfully returned client.
func NewSFTPClientContext(
	ctx context.Context,
	connConfig config.SSHConnection,
) (*SFTPClient, error) {
	client, err := NewClientContext(ctx, connConfig)
	if err != nil {
		// Check if it's a passphrase error - don't wrap it
		var passphraseErr *PassphraseRequiredError
		if errors.As(err, &passphraseErr) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to create SSH client: %w", err)
	}

	// Create SFTP client from SSH connection
	stop := context.AfterFunc(ctx, func() { client.Close() })
	sftpClient, err := sftp.NewClient(client.conn)
	if !stop() || ctx.Err() != nil {
		client.Close()
		return nil, ctx.Err()
	}
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to create SFTP client: %w", err)
	}

	return &SFTPClient{
		sshClient:  client,
		sftpClient: sftpClient,
	}, nil
}

// GetWorkingDir returns the current working directory of the SFTP connection.
func (s *SFTPClient) GetWorkingDir() (string, error) {
	if s.sftpClient == nil {
		return "", fmt.Errorf("SFTP client not connected")
	}
	return s.sftpClient.Getwd()
}

// Close closes the SFTP and SSH connections.
func (s *SFTPClient) Close() error {
	var err error
	if s.sftpClient != nil {
		err = s.sftpClient.Close()
	}
	if s.sshClient != nil {
		if closeErr := s.sshClient.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}
	return err
}

// ListFiles lists files in a directory (Remote).
func (s *SFTPClient) ListFiles(path string) ([]FileInfo, error) {
	return s.ListFilesContext(context.Background(), path)
}

// ListFilesContext reads one directory while allowing navigation to cancel.
func (s *SFTPClient) ListFilesContext(ctx context.Context, path string) ([]FileInfo, error) {
	if s.sftpClient == nil {
		return nil, fmt.Errorf("SFTP client not connected")
	}

	entries, err := s.sftpClient.ReadDirContext(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	files := make([]FileInfo, 0, len(entries))
	for _, entry := range entries {
		owner, group := getOwnerGroup(entry.Sys())

		files = append(files, FileInfo{
			Name:    entry.Name(),
			Size:    entry.Size(),
			IsDir:   entry.IsDir(),
			Mode:    entry.Mode().String(),
			ModTime: entry.ModTime(),
			Perm:    entry.Mode().String(),
			Owner:   owner,
			Group:   group,
		})
	}

	sortFiles(files)
	return files, nil
}

// ListLocalFiles lists files in a local directory.
func ListLocalFiles(path string) ([]FileInfo, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	files := make([]FileInfo, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		owner, group := getOwnerGroup(info.Sys())

		files = append(files, FileInfo{
			Name:    entry.Name(),
			Size:    info.Size(),
			IsDir:   entry.IsDir(),
			Mode:    info.Mode().String(),
			ModTime: info.ModTime(),
			Perm:    info.Mode().String(),
			Owner:   owner,
			Group:   group,
		})
	}

	sortFiles(files)
	return files, nil
}

// sortFiles sorts directories first, then files, alphabetically
func sortFiles(files []FileInfo) {
	sort.Slice(files, func(i, j int) bool {
		if files[i].IsDir != files[j].IsDir {
			return files[i].IsDir
		}
		return files[i].Name < files[j].Name
	})
}

// CreateFile creates a new empty file.
func (s *SFTPClient) CreateFile(path string) error {
	if s.sftpClient == nil {
		return fmt.Errorf("SFTP client not connected")
	}

	file, err := s.sftpClient.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	return file.Close()
}

// RenameFile renames a file.
func (s *SFTPClient) RenameFile(oldPath, newPath string) error {
	if s.sftpClient == nil {
		return fmt.Errorf("SFTP client not connected")
	}

	err := s.sftpClient.Rename(oldPath, newPath)
	if err != nil {
		return fmt.Errorf("failed to rename file: %w", err)
	}

	return nil
}

// CreateLocalFile creates a new empty file locally.
func CreateLocalFile(path string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("failed to create local file: %w", err)
	}
	return file.Close()
}

// RenameLocalFile renames a local file.
func RenameLocalFile(oldPath, newPath string) error {
	if oldPath == newPath {
		return nil
	}
	if _, err := os.Lstat(newPath); err == nil {
		return os.ErrExist
	} else if !os.IsNotExist(err) {
		return err
	}
	err := os.Rename(oldPath, newPath)
	if err != nil {
		return fmt.Errorf("failed to rename local file: %w", err)
	}
	return nil
}

// CreateLocalDirAndFile creates directory structure and file locally.
func CreateLocalDirAndFile(dir, filePath string) error {
	// Create directories if they don't exist
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}

	return CreateLocalFile(filePath)
}

// CreateDirAndFile creates directory structure and file remotely.
func (s *SFTPClient) CreateDirAndFile(dir, filePath string) error {
	if s.sftpClient == nil {
		return fmt.Errorf("SFTP client not connected")
	}

	// Create directories recursively
	if err := s.sftpClient.MkdirAll(dir); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}

	return s.CreateFile(filePath)
}

// DeleteLocalFile deletes a local file or directory.
func DeleteLocalFile(path string, isDir bool) error {
	if isDir {
		err := os.RemoveAll(path)
		if err != nil {
			return fmt.Errorf("failed to delete directory: %w", err)
		}
	} else {
		err := os.Remove(path)
		if err != nil {
			return fmt.Errorf("failed to delete file: %w", err)
		}
	}
	return nil
}

// DeleteFile deletes a remote file or directory.
func (s *SFTPClient) DeleteFile(path string, isDir bool) error {
	if s.sftpClient == nil {
		return fmt.Errorf("SFTP client not connected")
	}

	if isDir {
		// Remove directory recursively
		err := s.removeDir(path)
		if err != nil {
			return fmt.Errorf("failed to delete directory: %w", err)
		}
	} else {
		err := s.sftpClient.Remove(path)
		if err != nil {
			return fmt.Errorf("failed to delete file: %w", err)
		}
	}
	return nil
}

// removeDir recursively removes a directory
func (s *SFTPClient) removeDir(path string) error {
	// List directory contents
	entries, err := s.sftpClient.ReadDir(path)
	if err != nil {
		return err
	}

	// Remove all contents first
	for _, entry := range entries {
		entryPath := remotePath.Join(path, entry.Name())
		if entry.IsDir() {
			if err := s.removeDir(entryPath); err != nil {
				return err
			}
		} else {
			if err := s.sftpClient.Remove(entryPath); err != nil {
				return err
			}
		}
	}

	// Remove the directory itself
	return s.sftpClient.RemoveDirectory(path)
}
