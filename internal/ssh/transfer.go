package ssh

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
)

// Transfer copies a file or directory and reports incremental bytes staged.
// The context cancels at I/O boundaries. Existing destinations are refused.
func (s *SFTPClient) Transfer(
	ctx context.Context,
	upload bool,
	local, remote string,
	progress func(int64),
) error {
	return s.TransferWithControl(ctx, upload, local, remote, progress, nil)
}

// TransferWithControl shares a pause control across the entire directory
// tree. It checks for cancellation before publishing each staged file.
func (s *SFTPClient) TransferWithControl(
	ctx context.Context,
	upload bool,
	local, remote string,
	progress func(int64),
	control *TransferControl,
) error {
	if err := control.checkpoint(ctx); err != nil {
		return err
	}
	var info os.FileInfo
	var err error
	if upload {
		info, err = os.Lstat(local)
	} else {
		info, err = s.sftpClient.Lstat(remote)
	}
	if err != nil {
		return err
	}
	if info.IsDir() {
		var names []string
		if upload {
			entries, err := os.ReadDir(local)
			if err != nil {
				return err
			}
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
			if err := control.checkpoint(ctx); err != nil {
				return err
			}
			if err := s.sftpClient.Mkdir(remote); err != nil {
				return err
			}
		} else {
			entries, err := s.sftpClient.ReadDirContext(ctx, remote)
			if err != nil {
				return err
			}
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
			if err := control.checkpoint(ctx); err != nil {
				return err
			}
			if err := os.Mkdir(local, 0700); err != nil {
				return err
			}
		}
		for _, name := range names {
			if !filepath.IsLocal(name) || filepath.Base(name) != name || path.Base(name) != name ||
				name == "." {
				return errors.New("invalid entry in directory transfer")
			}
			if err := s.TransferWithControl(
				ctx,
				upload,
				filepath.Join(local, name),
				path.Join(remote, name),
				progress,
				control,
			); err != nil {
				return err
			}
		}
		return nil
	}
	if !info.Mode().IsRegular() {
		return errors.New("only regular files and directories can be transferred")
	}
	if upload {
		src, err := os.Open(local)
		if err != nil {
			return err
		}
		defer src.Close()
		if _, err := s.sftpClient.Lstat(remote); err == nil {
			return os.ErrExist
		} else if !os.IsNotExist(err) {
			return err
		}
		tmp := path.Join(path.Dir(remote), ".sxt-"+rand.Text()+".part")
		dst, err := s.sftpClient.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY)
		if err != nil {
			return err
		}
		if err := copyTransfer(ctx, dst, src, info.Size(), progress, control); err != nil {
			s.sftpClient.Remove(tmp)
			return err
		}
		if err := control.checkpoint(ctx); err != nil {
			s.sftpClient.Remove(tmp)
			return err
		}
		// SFTP v3 RENAME requires a new destination. Never request the
		// overwrite-capable posix-rename extension.
		if err := s.sftpClient.Rename(tmp, remote); err != nil {
			s.sftpClient.Remove(tmp)
			return err
		}
		return nil
	}
	if _, err := os.Lstat(local); err == nil {
		return os.ErrExist
	} else if !os.IsNotExist(err) {
		return err
	}
	src, err := s.sftpClient.Open(remote)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.CreateTemp(filepath.Dir(local), ".sxt-*.part")
	if err != nil {
		return err
	}
	defer os.Remove(dst.Name())
	if err := copyTransfer(ctx, dst, src, info.Size(), progress, control); err != nil {
		return err
	}
	if err := control.checkpoint(ctx); err != nil {
		return err
	}
	// Link publishes the completed file without replacing a concurrent edit.
	return os.Link(dst.Name(), local)
}

func copyTransfer(
	ctx context.Context,
	dst io.WriteCloser,
	src io.Reader,
	size int64,
	progress func(int64),
	control *TransferControl,
) (err error) {
	defer func() { err = errors.Join(err, dst.Close()) }()
	buf := make([]byte, 64*1024)
	var copied int64
	for {
		if err := control.checkpoint(ctx); err != nil {
			return err
		}
		n, readErr := src.Read(buf)
		if n > 0 {
			if err := control.checkpoint(ctx); err != nil {
				return err
			}
			w, err := dst.Write(buf[:n])
			if err != nil {
				return err
			}
			if w != n {
				return io.ErrShortWrite
			}
			copied += int64(w)
			if progress != nil {
				progress(int64(w))
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	if copied != size {
		return fmt.Errorf("source size changed during transfer (%d of %d bytes)", copied, size)
	}
	return ctx.Err()
}
