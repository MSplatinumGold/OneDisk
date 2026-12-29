//go:build windows

package winfspmount

import (
	"context"
	"path"

	"onedisk/pkg/manager"
	"onedisk/pkg/provider"
)

// Adapter maps a Windows drive letter (e.g. Z:\) via WinFsp to the OneDisk Manager.
// Connect the concrete cgofuse/winfsp host callbacks to these methods when building on Windows.
type Adapter struct {
	DriveID  string
	Location string
	Manager  *manager.Manager
}

func (a *Adapter) Readdir(virtualDir string) ([]provider.Entry, error) {
	if path.Clean("/"+virtualDir) == "/" {
		return a.Manager.ListRoot(a.DriveID), nil
	}
	return a.Manager.ListDir(context.Background(), virtualDir)
}

func (a *Adapter) Write(virtualPath string, data []byte) error {
	_, err := a.Manager.WriteFile(context.Background(), virtualPath, data)
	return err
}
